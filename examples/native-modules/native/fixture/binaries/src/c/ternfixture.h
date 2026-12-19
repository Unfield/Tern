// The fixture's C library: what a binding generator's FFI header looks
// like (a static library with a module map, and Swift bindings beside it).
#pragma once
#include <stdint.h>

int32_t ternfixture_sum(int32_t a, int32_t b);
