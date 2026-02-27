package wasmtime

// #include "shims.h"
import "C"

// ValRaw represents an untyped raw WebAssembly value.
//
// This is used with CallUnchecked and NewFuncUnchecked for high-performance
// paths that skip per-call type validation. The caller is responsible for
// ensuring correct types are used.
type ValRaw struct {
	val C.wasmtime_val_raw_t
}

// SetI32 sets this raw value to the given i32.
func (v *ValRaw) SetI32(val int32) { C.go_wasmtime_val_raw_i32_set(&v.val, C.int32_t(val)) }

// GetI32 returns this raw value as an i32.
func (v *ValRaw) GetI32() int32 { return int32(C.go_wasmtime_val_raw_i32_get(&v.val)) }

// SetI64 sets this raw value to the given i64.
func (v *ValRaw) SetI64(val int64) { C.go_wasmtime_val_raw_i64_set(&v.val, C.int64_t(val)) }

// GetI64 returns this raw value as an i64.
func (v *ValRaw) GetI64() int64 { return int64(C.go_wasmtime_val_raw_i64_get(&v.val)) }

// SetF32 sets this raw value to the given f32.
func (v *ValRaw) SetF32(val float32) { C.go_wasmtime_val_raw_f32_set(&v.val, C.float(val)) }

// GetF32 returns this raw value as an f32.
func (v *ValRaw) GetF32() float32 { return float32(C.go_wasmtime_val_raw_f32_get(&v.val)) }

// SetF64 sets this raw value to the given f64.
func (v *ValRaw) SetF64(val float64) { C.go_wasmtime_val_raw_f64_set(&v.val, C.double(val)) }

// GetF64 returns this raw value as an f64.
func (v *ValRaw) GetF64() float64 { return float64(C.go_wasmtime_val_raw_f64_get(&v.val)) }
