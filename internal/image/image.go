/* 8-bit format is the dominant for .png, so other types should be ignored with a code 
like this:

switch concreteImg := img.(type) {
case *image.RGBA:
    // Safely embed your text bits in standard 8-bit channels
case *image.Paletted:
    // Reject or handle indexed color safely
default:
    // Safely reject unsupported 1-bit, 4-bit, or 16-bit formats

} */