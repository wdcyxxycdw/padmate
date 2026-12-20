#import <Foundation/Foundation.h>
#import <CoreBluetooth/CoreBluetooth.h>
#import "radio_darwin.h"
#import "_cgo_export.h"

static CBUUID *uuid(NSString *value) { return [CBUUID UUIDWithString:value]; }
static CBUUID *service(void) { return uuid(@"ab7de9be-89fe-49ad-828f-118f09df7fd0"); }
static CBUUID *command(void) { return uuid(@"649d4ac9-8eb7-4e6c-af44-1ea54fe5f005"); }
static CBUUID *reply(void) { return uuid(@"c765a961-d9d8-4d36-a20a-5315b111836a"); }

@interface PMRadio : NSObject <CBCentralManagerDelegate,CBPeripheralDelegate> {
@public
    uintptr_t token;
    dispatch_queue_t queue;
    CBCentralManager *central;
    NSMutableDictionary *seen, *pads, *inputs, *writers;
    BOOL scanning;
}
@end

@implementation PMRadio
- (void)centralManagerDidUpdateState:(CBCentralManager *)manager {
    if (!token) return;
    if (manager.state != CBManagerStatePoweredOn) {
        for (NSNumber *key in pads) macNotify(token,key.unsignedIntValue,0,NULL,0);
        [seen removeAllObjects];
    } else if (scanning) {
        [manager scanForPeripheralsWithServices:nil options:@{CBCentralManagerScanOptionAllowDuplicatesKey:@YES}];
    } else if (manager.isScanning) [manager stopScan];
}
- (void)centralManager:(CBCentralManager *)manager didDiscoverPeripheral:(CBPeripheral *)p
    advertisementData:(NSDictionary *)advert RSSI:(NSNumber *)rssi {
    NSData *d = advert[CBAdvertisementDataManufacturerDataKey];
    if (!token || !scanning || d.length < 18) return;
    uint64_t addr = macAdvert(token,(char *)p.identifier.UUIDString.UTF8String,
                              (void *)d.bytes,(int)d.length,rssi.intValue);
    if (addr) {
        if (seen.count >= 64) [seen removeAllObjects];
        seen[@(addr)] = p;
    }
}
- (NSNumber *)key:(CBPeripheral *)p {
    for (NSNumber *key in pads) if (pads[key] == p) return key;
    return nil;
}
- (void)lost:(CBPeripheral *)p {
    NSNumber *key = [self key:p];
    if (key && token) macNotify(token,key.unsignedIntValue,0,NULL,0);
}
- (void)centralManager:(CBCentralManager *)manager didConnectPeripheral:(CBPeripheral *)p {
    if ([self key:p]) [p discoverServices:@[service()]];
}
- (void)centralManager:(CBCentralManager *)manager didFailToConnectPeripheral:(CBPeripheral *)p error:(NSError *)error {
    [self lost:p];
}
- (void)centralManager:(CBCentralManager *)manager didDisconnectPeripheral:(CBPeripheral *)p error:(NSError *)error {
    [self lost:p];
}
- (void)peripheral:(CBPeripheral *)p didDiscoverServices:(NSError *)error {
    NSNumber *key = [self key:p];
    if (!key) return;
    for (CBService *s in p.services) {
        if (!error && [s.UUID isEqual:service()]) {
            [p discoverCharacteristics:@[command(),reply(),inputs[key]] forService:s];
            return;
        }
    }
    [self lost:p];
}
- (void)peripheral:(CBPeripheral *)p didDiscoverCharacteristicsForService:(CBService *)s error:(NSError *)error {
    NSNumber *key = [self key:p];
    if (!key) return;
    CBCharacteristic *response = nil, *report = nil;
    for (CBCharacteristic *c in s.characteristics) {
        if ([c.UUID isEqual:command()] && (c.properties & CBCharacteristicPropertyWriteWithoutResponse)) writers[key] = c;
        if ([c.UUID isEqual:reply()]) response = c;
        if ([c.UUID isEqual:inputs[key]]) report = c;
    }
    if (error || !response || !report || !writers[key]) { [self lost:p]; return; }
    [p setNotifyValue:YES forCharacteristic:response];
    [p setNotifyValue:YES forCharacteristic:report];
}
- (void)peripheral:(CBPeripheral *)p didUpdateNotificationStateForCharacteristic:(CBCharacteristic *)c error:(NSError *)error {
    NSNumber *key = [self key:p];
    if (!key) return;
    if (error || !c.isNotifying) { [self lost:p]; return; }
    int count = 0;
    for (CBCharacteristic *ch in c.service.characteristics)
        if (ch.isNotifying && ([ch.UUID isEqual:reply()] || [ch.UUID isEqual:inputs[key]])) count++;
    if (count == 2) macNotify(token,key.unsignedIntValue,1,NULL,0);
}
- (void)peripheral:(CBPeripheral *)p didUpdateValueForCharacteristic:(CBCharacteristic *)c error:(NSError *)error {
    NSNumber *key = [self key:p];
    if (!key || error || !c.value) return;
    int kind = [c.UUID isEqual:reply()] ? 2 : [c.UUID isEqual:inputs[key]] ? 3 : 0;
    if (kind) macNotify(token,key.unsignedIntValue,kind,(void *)c.value.bytes,(int)c.value.length);
}
@end

// One serial delegate queue owns the maps. Close drains it before Go
// invalidates the handle. No dispatch block retains a Go pointer.
void *radioNew(uintptr_t handle) {
    PMRadio *r = [PMRadio new];
    r->token = handle;
    r->queue = dispatch_queue_create("padmate.bluetooth",DISPATCH_QUEUE_SERIAL);
    r->seen = [NSMutableDictionary new];
    r->pads = [NSMutableDictionary new];
    r->writers = [NSMutableDictionary new];
    r->inputs = [NSMutableDictionary new];
    return r;
}
void radioScan(void *radio,int on) {
    PMRadio *r = radio;
    dispatch_async(r->queue, ^{ @autoreleasepool {
        r->scanning = on;
        if (!r->central && on)
            r->central = [[CBCentralManager alloc] initWithDelegate:r queue:r->queue];
        else if (r->central) [r centralManagerDidUpdateState:r->central];
    }});
}
void radioConnect(void *radio,uint64_t addr,uint32_t link,int side) {
    PMRadio *r = radio;
    dispatch_async(r->queue, ^{ @autoreleasepool {
        CBPeripheral *p = r->seen[@(addr)];
        if (!p || [r key:p] || r->central.state != CBManagerStatePoweredOn) {
            macNotify(r->token,link,0,NULL,0);
            return;
        }
        r->pads[@(link)] = p;
        r->inputs[@(link)] = uuid(side == 1 ? @"cc1bbbb5-7354-4d32-a716-a81cb241a32a" : @"d5a9e01e-2ffc-4cca-b20c-8b67142bf442");
        p.delegate = r;
        [r->central connectPeripheral:p options:nil];
    }});
}
int radioWrite(void *radio,uint32_t link,void *bytes,int len) {
    PMRadio *r = radio;
    __block int ok = 0;
    dispatch_sync(r->queue, ^{ @autoreleasepool {
        CBPeripheral *p = r->pads[@(link)];
        CBCharacteristic *w = r->writers[@(link)];
        if (w && p.state == CBPeripheralStateConnected && p.canSendWriteWithoutResponse) {
            [p writeValue:[NSData dataWithBytes:bytes length:len] forCharacteristic:w type:CBCharacteristicWriteWithoutResponse];
            ok = 1;
        }
    }});
    return ok;
}
void radioDrop(void *radio,uint32_t link) {
    PMRadio *r = radio;
    dispatch_sync(r->queue, ^{ @autoreleasepool {
        CBPeripheral *p = r->pads[@(link)];
        p.delegate = nil;
        if (p && r->central.state == CBManagerStatePoweredOn) [r->central cancelPeripheralConnection:p];
        [r->pads removeObjectForKey:@(link)];
        [r->writers removeObjectForKey:@(link)];
        [r->inputs removeObjectForKey:@(link)];
    }});
}
void radioClose(void *radio) {
    PMRadio *r = radio;
    dispatch_sync(r->queue, ^{ @autoreleasepool {
        r->token = 0;
        r->central.delegate = nil;
        if (r->central.isScanning) [r->central stopScan];
        [r->central release];
        [r->seen release]; [r->pads release]; [r->writers release]; [r->inputs release];
        r->seen = r->pads = r->writers = r->inputs = nil;
    }});
    dispatch_release(r->queue);
    [r release];
}
