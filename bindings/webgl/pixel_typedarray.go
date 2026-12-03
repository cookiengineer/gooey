//go:build wasm

package webgl

import "syscall/js"

// Maps a DataType to the TypedArray constructor and element size that a pixel
// call requires. A DataType that is not a pixel type answers ("", 0).
func pixel_typedarray(kind DataType) (string, int) {

	switch kind {
	case DataTypeByte:
		return "Int8Array", 1
	case DataTypeUnsignedByte:
		return "Uint8Array", 1
	case DataTypeShort:
		return "Int16Array", 2
	case DataTypeUnsignedShort, DataTypeHalfFloat:
		return "Uint16Array", 2
	case DataTypeInt:
		return "Int32Array", 4
	case DataTypeUnsignedInt:
		return "Uint32Array", 4
	case DataTypeFloat:
		return "Float32Array", 4
	}

	return "", 0

}

// Returns the number of components one pixel of a format carries.
func format_components(format TextureFormat) int {

	switch format {
	case TextureFormatAlpha, TextureFormatDepthComponent, TextureFormatDepthComponent16,
		TextureFormatDepthComponent24, TextureFormatDepthComponent32F, TextureFormatLuminance,
		TextureFormatR8, TextureFormatR32F, TextureFormatRed, TextureFormatRedInteger:
		return 1
	case TextureFormatDepthStencil, TextureFormatDepth24Stencil8, TextureFormatLuminanceAlpha,
		TextureFormatRG, TextureFormatRG8:
		return 2
	case TextureFormatRGB, TextureFormatRGB8, TextureFormatRGB16F, TextureFormatRGB32F,
		TextureFormatRGBInteger, TextureFormatSRGB8:
		return 3
	case TextureFormatRGBA, TextureFormatRGBA8, TextureFormatRGBA16F, TextureFormatRGBA32F,
		TextureFormatRGBAInteger, TextureFormatSRGB8Alpha8:
		return 4
	}

	return 0

}

// Builds the TypedArray view an upload needs.
func pixels_to_typedarray(staging *typed_array_staging, kind DataType, data []byte) js.Value {

	constructor, size := pixel_typedarray(kind)

	if constructor == "" || len(data) == 0 || len(data)%size != 0 {
		return js.Undefined()
	}

	staging.resize(len(data))
	copy(staging.bytes[0:len(data)], data)

	return slice_to_typedarray(staging, constructor, len(data), len(data)/size)

}

// Builds the TypedArray view a read-back writes into.
func new_pixel_typedarray(kind DataType, elements int) js.Value {

	constructor, _ := pixel_typedarray(kind)

	if constructor == "" || elements <= 0 {
		return js.Undefined()
	}

	return js.Global().Get(constructor).New(elements)

}
