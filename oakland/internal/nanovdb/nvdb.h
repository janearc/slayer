#ifndef SLAYER_NVDB_H
#define SLAYER_NVDB_H
#include <stddef.h>
#ifdef __cplusplus
extern "C" {
#endif
void *slayer_nvdb_open(const void *data, size_t size, double bounds[7]);
void slayer_nvdb_close(void *handle);
double slayer_nvdb_sample(void *handle, double x, double y, double z);
void *slayer_nvdb_encode(const char *name, double pitch, const double origin[3],
  const int dims[3], const float *samples, size_t *size);
#ifdef __cplusplus
}
#endif
#endif
