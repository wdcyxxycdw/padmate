#include <stdint.h>
void *radioNew(uintptr_t handle);
void radioScan(void *radio, int on);
void radioConnect(void *radio, uint64_t addr, uint32_t link, int side);
void radioDrop(void *radio, uint32_t link);
int radioWrite(void *radio, uint32_t link, void *data, int len);
void radioClose(void *radio);
