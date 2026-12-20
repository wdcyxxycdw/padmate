#include <IOKit/IOCFPlugIn.h>
#include <IOKit/usb/IOUSBLib.h>
#include <IOKit/hid/IOHIDManager.h>
#include <stdint.h>
#include <string.h>

// The HID input interface stays with macOS. Only the vendor bulk
// interface of the same physical device is opened, without seizing it.
static int activate(IOUSBInterfaceInterface **usb, uint32_t location) {
    UInt16 vid, pid;
    UInt32 loc;
    UInt8 number, cls, count;
    if ((*usb)->GetDeviceVendor(usb,&vid) || vid!=0x057e ||
        (*usb)->GetDeviceProduct(usb,&pid) || pid!=0x2069 ||
        (*usb)->GetLocationID(usb,&loc) || loc!=location ||
        (*usb)->GetInterfaceNumber(usb,&number) || number!=1 ||
        (*usb)->GetInterfaceClass(usb,&cls) || cls!=255 ||
        (*usb)->GetNumEndpoints(usb,&count) || count!=2) return 0;
    if ((*usb)->USBInterfaceOpen(usb)) return 0;
    int ok=0;
    for (UInt8 pipe=1;pipe<=count;pipe++) {
        UInt8 dir,ep,type,interval;
        UInt16 size;
        if ((*usb)->GetPipeProperties(usb,pipe,&dir,&ep,&type,&size,&interval) ||
            dir!=kUSBOut || type!=kUSBBulk || ep!=2) continue;
        // Enable wired reports for this connection only.
        uint8_t enable[]={3,0x91,0,0x0d,0,8,0,0,1,0,255,255,255,255,255,255};
        ok=(*usb)->WritePipeTO(usb,pipe,enable,sizeof(enable),200,300)==0;
        break;
    }
    (*usb)->USBInterfaceClose(usb);
    return ok;
}
int proEnable(uint32_t location) {
    io_iterator_t iter;
    if (!location || IOServiceGetMatchingServices(kIOMainPortDefault,IOServiceMatching(kIOUSBInterfaceClassName),&iter)) return 0;
    io_service_t s;
    int success=0;
    while (!success && (s=IOIteratorNext(iter))) {
        IOCFPlugInInterface **plugin=NULL;
        SInt32 score;
        CFNumberRef product=IORegistryEntryCreateCFProperty(s,CFSTR("idProduct"),NULL,0);
        int pid=0;
        if(product){CFNumberGetValue(product,kCFNumberIntType,&pid);CFRelease(product);}
        if(pid==0x2069 && !IOCreatePlugInInterfaceForService(s,kIOUSBInterfaceUserClientTypeID,kIOCFPlugInInterfaceID,&plugin,&score)){
            IOUSBInterfaceInterface **usb=NULL;
            if (!(*plugin)->QueryInterface(plugin,CFUUIDGetUUIDBytes(kIOUSBInterfaceInterfaceID),(void **)&usb)){
                success=activate(usb,location);
                (*usb)->Release(usb);
            }
            IODestroyPlugInInterface(plugin);
        }
        IOObjectRelease(s);
    }
    IOObjectRelease(iter);
    return success;
}

#include "_cgo_export.h"
static uint32_t port(IOHIDDeviceRef d) {
    CFNumberRef n=IOHIDDeviceGetProperty(d,CFSTR(kIOHIDLocationIDKey));
    uint32_t id=0;
    if(n && CFGetTypeID(n)==CFNumberGetTypeID()) CFNumberGetValue(n,kCFNumberSInt32Type,&id);
    return id;
}
static void arrived(void *ctx,IOReturn status,void *sender,IOHIDDeviceRef d) {
    if (!status) proChange((uintptr_t)ctx,port(d),1,NULL);
}
static void gone(void *ctx,IOReturn status,void *sender,IOHIDDeviceRef d) {
    proChange((uintptr_t)ctx,port(d),0,NULL);
}
static void sample(void *ctx,IOReturn status,void *sender,IOHIDReportType type,
                   uint32_t id,uint8_t *data,CFIndex len) {
    if (!status && type==kIOHIDReportTypeInput && id==9 && len==64 && data[0]==9)
        proChange((uintptr_t)ctx,port(sender),2,data);
}
IOHIDManagerRef proStart(uintptr_t key) {
    IOHIDManagerRef m=IOHIDManagerCreate(NULL,0);
    if(!m) return NULL;
    int v=0x057e,p=0x2069;
    const void *keys[]={CFSTR("VendorID"),CFSTR("ProductID"),CFSTR("Transport")};
    const void *values[]={CFNumberCreate(NULL,kCFNumberIntType,&v),
                          CFNumberCreate(NULL,kCFNumberIntType,&p),CFSTR("USB")};
    CFDictionaryRef match=CFDictionaryCreate(NULL,keys,values,3,&kCFTypeDictionaryKeyCallBacks,&kCFTypeDictionaryValueCallBacks);
    IOHIDManagerSetDeviceMatching(m,match);
    CFRelease(match);CFRelease(values[0]);CFRelease(values[1]);
    IOHIDManagerRegisterDeviceMatchingCallback(m,arrived,(void *)key);
    IOHIDManagerRegisterDeviceRemovalCallback(m,gone,(void *)key);
    IOHIDManagerRegisterInputReportCallback(m,sample,(void *)key);
    IOHIDManagerScheduleWithRunLoop(m,CFRunLoopGetCurrent(),kCFRunLoopDefaultMode);
    IOHIDManagerOpen(m,0);
    return m;
}
void proRun(void) { CFRunLoopRunInMode(kCFRunLoopDefaultMode,0.025,true); }
void proEnd(IOHIDManagerRef m) {
    IOHIDManagerUnscheduleFromRunLoop(m,CFRunLoopGetCurrent(),kCFRunLoopDefaultMode);
    IOHIDManagerClose(m,0);
    CFRelease(m);
}
