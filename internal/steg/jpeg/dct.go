package steg 

import "math"

//dct1D() – Converts pixel values into frequency values

const blockSize = 8

func dct1D(in [blockSize]float64) [blockSize]float64 {
	var out [blockSize]float64
	for u := 0; u < blockSize; u++ {
		var sum float64
		for x := 0; x < blockSize; x++ {
			angle := (math.Pi / blockSize) * (float64(x) + 0.5) * float64(u)
			sum += in[x] * math.Cos(angle)
		}
		alpha := math.Sqrt(1.0 / blockSize)
		if u > 0 {
			alpha = math.Sqrt(2.0 / blockSize)
		}
		out[u] = alpha * sum
	}
	return out
}

//idct1D() – Reverses the transformation

func idct1D(in [blockSize]float64) [blockSize]float64 {
	var out [blockSize]float64
	for x := 0; x < blockSize; x++ {
		var sum float64
		for u := 0; u < blockSize; u++ {
			alpha := math.Sqrt(1.0 / blockSize)
			if u > 0 {
				alpha = math.Sqrt(2.0 / blockSize)
			}
			angle := (math.Pi / blockSize) * (float64(x) + 0.5) * float64(u)
			sum += alpha * in[u] * math.Cos(angle)
		}
		out[x] = sum
	}
	return out
}

//dct2D() – Transforms an 8×8 image block

func dct2D(block [blockSize][blockSize]float64) [blockSize][blockSize]float64 {
	var temp, out [blockSize][blockSize]float64
	for r := 0; r < blockSize; r++ {
		temp[r] = dct1D(block[r])
	}
	for c := 0; c < blockSize; c++ {
		var col [blockSize]float64
		for r := 0; r < blockSize; r++ {
			col[r] = temp[r][c]
		}
		transformed := dct1D(col)
		for r := 0; r < blockSize; r++ {
			out[r][c] = transformed[r]
		}
	}
	return out
}

//idct2D() – Reconstructs the image block

func idct2D(block [blockSize][blockSize]float64) [blockSize][blockSize]float64 {
	var temp, out [blockSize][blockSize]float64
	for c := 0; c < blockSize; c++ {
		var col [blockSize]float64
		for r := 0; r < blockSize; r++ {
			col[r] = block[r][c]
		}
		invCol := idct1D(col)
		for r := 0; r < blockSize; r++ {
			temp[r][c] = invCol[r]
		}
	}
	for r := 0; r < blockSize; r++ {
		out[r] = idct1D(temp[r])
	}
	return out
}