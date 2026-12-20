#include <IOKit/IOCFPlugIn.h>
#include <IOKit/usb/IOUSBLib.h>
#include <stdlib.h>
#include "_cgo_export.h"

// All callbacks run on the native reader's CFRunLoop. Only open the
// unclaimed XUSB interrupt interface. No detach, output or mode changes.
typedef struct Vader {
    struct Vader *next;
    IOUSBInterfaceInterface **usb;
    CFRunLoopSourceRef source;
    uintptr_t key;
    uint32_t port;
    uint64_t registryID;
    UInt8 pipe;
    int pending;
    uint8_t report[64];
} Vader;

static void received(void *, IOReturn, void *);

static int submit(Vader *v) {
    v->pending = !(*v->usb)->ReadPipeAsync(v->usb, v->pipe, v->report,
                                            sizeof(v->report), received, v);
    return v->pending;
}

static void received(void *ctx, IOReturn status, void *length) {
    Vader *v = ctx;
    v->pending = 0;
    if (!v->key) return;
    if (status == kIOReturnSuccess) {
        if ((uintptr_t)length == 20 && !v->report[0] && v->report[1] == 20)
            proChange(v->key, v->port, 3, v->report);
        if (submit(v)) return;
    }
    proChange(v->key, v->port, 0, NULL);
}

static void disposeVader(Vader *v) {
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

static Vader *openVader(io_service_t s, uint64_t id, uintptr_t key) {
    if (property(s, CFSTR("idVendor")) != 0x37d7 ||
        property(s, CFSTR("idProduct")) != 0x2401 ||
        property(s, CFSTR("bInterfaceNumber")) != 0 ||
        property(s, CFSTR("bInterfaceClass")) != 255 ||
        property(s, CFSTR("bInterfaceSubClass")) != 93 ||
        property(s, CFSTR("bInterfaceProtocol")) != 1) return NULL;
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
    Vader *v = calloc(1, sizeof(*v));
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
        if (submit(v)) return v;
        break;
    }
    disposeVader(v);
    return NULL;
}

Vader *vaderScan(Vader *head, uintptr_t key) {
    for (Vader **p = &head; *p;) {
        Vader *v = *p;
        if (v->pending) {
            p = &v->next;
        } else {
            *p = v->next;
            disposeVader(v);
        }
    }
    io_iterator_t iter;
    if (IOServiceGetMatchingServices(kIOMainPortDefault,
            IOServiceMatching(kIOUSBInterfaceClassName), &iter)) return head;
    io_service_t s;
    while ((s = IOIteratorNext(iter))) {
        uint64_t id;
        if (!IORegistryEntryGetRegistryEntryID(s, &id)) {
            Vader *v = head;
            while (v && v->registryID != id) v = v->next;
            if (!v && (v = openVader(s, id, key))) {
                v->next = head;
                head = v;
            }
        }
        IOObjectRelease(s);
    }
    IOObjectRelease(iter);
    return head;
}

void vaderStop(Vader *head) {
    for (Vader *v = head; v; v = v->next) {
        v->key = 0;
        if (v->pending) (*v->usb)->AbortPipe(v->usb, v->pipe);
    }
    CFAbsoluteTime deadline = CFAbsoluteTimeGetCurrent() + 0.5;
    while (head) {
        Vader *next = head->next;
        while (head->pending && CFAbsoluteTimeGetCurrent() < deadline)
            CFRunLoopRunInMode(kCFRunLoopDefaultMode, 0.025, true);
        disposeVader(head);
        head = next;
    }
}
