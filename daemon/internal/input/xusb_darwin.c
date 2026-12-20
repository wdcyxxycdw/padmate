#include <IOKit/IOCFPlugIn.h>
#include <IOKit/usb/IOUSBLib.h>
#include <stdlib.h>
#include "_cgo_export.h"

// All callbacks run on the native reader's CFRunLoop. Only open the
// unclaimed XUSB interrupt interface. No detach, output or mode changes.
typedef struct XUSB {
    struct XUSB *next;
    IOUSBInterfaceInterface **usb;
    CFRunLoopSourceRef source;
    uintptr_t key;
    uint32_t port;
    uint64_t registryID;
    UInt8 pipe;
    int pending;
    uint8_t report[64];
} XUSB;

static void received(void *, IOReturn, void *);

static int submit(XUSB *v) {
    v->pending = !(*v->usb)->ReadPipeAsync(v->usb, v->pipe, v->report,
                                            sizeof(v->report), received, v);
    return v->pending;
}

static void received(void *ctx, IOReturn status, void *length) {
    XUSB *v = ctx;
    v->pending = 0;
    if (!v->key) return;
    if (status == kIOReturnSuccess) {
        if ((uintptr_t)length == 20 && !v->report[0] && v->report[1] == 20)
            proChange(v->key, v->port, 3, v->report);
        if (submit(v)) return;
    }
    proChange(v->key, v->port, 0, NULL);
}

static void disposeXUSB(XUSB *v) {
    if (v->source) {
        CFRunLoopRemoveSource(CFRunLoopGetCurrent(), v->source, kCFRunLoopDefaultMode);
        CFRelease(v->source);
    }
    (*v->usb)->USBInterfaceClose(v->usb);
    (*v->usb)->Release(v->usb);
    free(v);
}

static int property(io_service_t s, CFStringRef key) {
    CFTypeRef n = IORegistryEntryCreateCFProperty(s, key, NULL, 0);
    int result = -1;
    if (n) {
        if (CFGetTypeID(n) == CFNumberGetTypeID())
            CFNumberGetValue(n, kCFNumberIntType, &result);
        CFRelease(n);
    }
    return result;
}

static XUSB *openXUSB(io_service_t s, uint64_t id, uintptr_t key) {
    int vendor = property(s, CFSTR("idVendor"));
    int product = property(s, CFSTR("idProduct"));
    if (!xusbMatch(key, property(s, CFSTR("bInterfaceClass")),
                   property(s, CFSTR("bInterfaceSubClass")),
                   property(s, CFSTR("bInterfaceProtocol")), vendor, product)) return NULL;
    IOCFPlugInInterface **plugin = NULL;
    IOUSBInterfaceInterface **usb = NULL;
    SInt32 score;
    if (IOCreatePlugInInterfaceForService(s, kIOUSBInterfaceUserClientTypeID,
            kIOCFPlugInInterfaceID, &plugin, &score)) return NULL;
    HRESULT result = (*plugin)->QueryInterface(plugin,
            CFUUIDGetUUIDBytes(kIOUSBInterfaceInterfaceID), (void **)&usb);
    IODestroyPlugInInterface(plugin);
    if (result || !usb) return NULL;
    UInt8 count;
    UInt32 port;
    if ((*usb)->GetLocationID(usb, &port) || !port ||
        (*usb)->GetNumEndpoints(usb, &count) || (*usb)->USBInterfaceOpen(usb)) {
        (*usb)->Release(usb);
        return NULL;
    }
    XUSB *v = calloc(1, sizeof(*v));
    if (!v) {
        (*usb)->USBInterfaceClose(usb);
        (*usb)->Release(usb);
        return NULL;
    }
    v->usb = usb;
    v->key = key;
    v->port = port;
    v->registryID = id;
    for (int i = 1; i <= count; i++) {
        UInt8 dir, ep, type, interval;
        UInt16 size;
        if ((*usb)->GetPipeProperties(usb, i, &dir, &ep, &type, &size, &interval) ||
            dir != kUSBIn || type != kUSBInterrupt || size < 20 || size > 64) continue;
        v->pipe = i;
        if ((*usb)->CreateInterfaceAsyncEventSource(usb, &v->source)) break;
        CFRunLoopAddSource(CFRunLoopGetCurrent(), v->source, kCFRunLoopDefaultMode);
        if (submit(v)) {
            char name[512] = {0};
            CFTypeRef value = IORegistryEntryCreateCFProperty(s, CFSTR("USB Product Name"), NULL, 0);
            if (value) {
                if (CFGetTypeID(value) == CFStringGetTypeID() &&
                    !CFStringGetCString(value, name, sizeof(name), kCFStringEncodingUTF8))
                    name[0] = 0;
                CFRelease(value);
            }
            xusbAttach(key, port, vendor, product, name);
            return v;
        }
        break;
    }
    disposeXUSB(v);
    return NULL;
}

XUSB *xusbScan(XUSB *head, uintptr_t key) {
    for (XUSB **p = &head; *p;) {
        XUSB *v = *p;
        if (v->pending) {
            p = &v->next;
        } else {
            *p = v->next;
            disposeXUSB(v);
        }
    }
    io_iterator_t iter;
    if (IOServiceGetMatchingServices(kIOMainPortDefault,
            IOServiceMatching(kIOUSBInterfaceClassName), &iter)) return head;
    io_service_t s;
    while ((s = IOIteratorNext(iter))) {
        uint64_t id;
        if (!IORegistryEntryGetRegistryEntryID(s, &id)) {
            XUSB *v = head;
            while (v && v->registryID != id) v = v->next;
            if (!v && (v = openXUSB(s, id, key))) {
                v->next = head;
                head = v;
            }
        }
        IOObjectRelease(s);
    }
    IOObjectRelease(iter);
    return head;
}

void xusbStop(XUSB *head) {
    for (XUSB *v = head; v; v = v->next) {
        v->key = 0;
        if (v->pending) (*v->usb)->AbortPipe(v->usb, v->pipe);
    }
    CFAbsoluteTime deadline = CFAbsoluteTimeGetCurrent() + 0.5;
    while (head) {
        XUSB *next = head->next;
        while (head->pending && CFAbsoluteTimeGetCurrent() < deadline)
            CFRunLoopRunInMode(kCFRunLoopDefaultMode, 0.025, true);
        disposeXUSB(head);
        head = next;
    }
}
