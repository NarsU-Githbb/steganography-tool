package steg

import (

    "bytes"
    "os"
	  "fmt"
    "io"
	"go-audio/wav"
	 "github.com/go-audio/audio"
)


type WavData struct {

AudioFormat uint16
NumChannels uint16
SampleRate uint32
ByteRate uint32
BlockAlign uint16
BitsPerSample uint16
Samples *audio.IntBuffer
DataSize uint32
}

//steganography header size here (fix later if wrong)

const HeaderBits = 32

func (w *WavData) WavCapacity() int {

	if w == nil || w.Samples == nil {
        return 0
    }

   rawCapacity := len(w.Samples.Data)

    usablePayload := rawCapacity - HeaderBits

    if usablePayload < 0 {
        return 0
    }

    return usablePayload
}

/*something to fix maybe:

Your calculations assume the types returned by the decoder are compatible with the fields 
in your struct. If necessary, use explicit conversions.*/

func ReadWAVData(inputPath string) (*WavData, error) {

f, err := os.Open(inputPath)
   if err != nil {
        return nil, fmt.Errorf("opening WAV: %w", err)
    }
    defer f.Close()

//decoder checks the WAV structure (that includes most of the wavdata info in the headerbits)
d := NewDecoder(f)
    if !d.IsValidFile() {
        return nil, fmt.Errorf("invalid WAV file")
    }

    //This reads the WAV metadata.
    d.ReadInfo()

    if err := d.Err(); err != nil {
        return nil, fmt.Errorf("reading WAV metadata: %w", err)
    }	
    
    //this checks that the wav format is pcm

    if d.WavAudioFormat != 1 {
        return nil, fmt.Errorf("unsupported WAV format: %d", d.WavAudioFormat)
    }

    //this extracts the actual samples we are hiding the message to
    samples, err := d.FullPCMBuffer()
    if err != nil {
        return nil, fmt.Errorf("reading PCM samples: %w", err)
    }

    bitsPerSample := d.BitDepth
    numChannels := d.NumChans
    sampleRate := d.SampleRate

    bytesPerSample := bitsPerSample / 8
    blockAlign := bytesPerSample * numChannels

return &WavData{
	    AudioFormat:   d.WavAudioFormat,
        NumChannels:   numChannels,
        SampleRate:    sampleRate,
        ByteRate:      sampleRate * uint32(blockAlign),
        BlockAlign:    blockAlign,
        BitsPerSample: bitsPerSample,
        Samples:       samples,
        DataSize:      uint32(d.PCMSize),
	}, nil
}

//used for decoding

func ReadWAVDataBytes(fileBytes []byte) (*WavData, error) {

    reader := bytes.NewReader(fileBytes)
    d := wav.NewDecoder(reader)

    if !d.IsValidFile() {
        return nil, fmt.Errorf("invalid WAV file")
    }

    d.ReadInfo()

    if err := d.Err(); err != nil {
        return nil, fmt.Errorf("reading WAV metadata: %w", err)
    }

    if d.WavAudioFormat != 1 {
        return nil, fmt.Errorf("unsupported WAV format: %d", d.WavAudioFormat)
    }

    samples, err := d.FullPCMBuffer()
    if err != nil {
        return nil, fmt.Errorf("reading PCM samples: %w", err)
    }

    bitsPerSample := d.BitDepth
    numChannels := d.NumChans
    sampleRate := d.SampleRate

    blockAlign := (bitsPerSample / 8) * numChannels

    return &WavData{
        AudioFormat:   d.WavAudioFormat,
        NumChannels:   numChannels,
        SampleRate:    sampleRate,
        ByteRate:      sampleRate * uint32(blockAlign),
        BlockAlign:    blockAlign,
        BitsPerSample: bitsPerSample,
        Samples:       samples,
        DataSize:      uint32(d.PCMSize),
    }, nil
}

//embedding 1 bit per sample

func WriteWavData(w *WavData) ([]byte, error) {
    if w == nil || w.Samples == nil {
        return nil, fmt.Errorf("WAV data or samples are nil")
    }

    tmp, err := os.CreateTemp("", "steg-*.wav")
    if err != nil {
        return nil, err
    }

    //This retrieves the full path of the temporary file.

    tmpName := tmp.Name()

    /*deletes the temporary file:
    This means your temporary file won't remain on the computer after the function finishes.
    */
    defer os.Remove(tmpName)
    defer tmp.Close()

    encoder := wav.NewEncoder(
        tmp,
        int(w.SampleRate),
        int(w.BitsPerSample),
        int(w.NumChannels),
        int(w.AudioFormat),
    )

    if err := encoder.Write(w.Samples); err != nil {
        return nil, fmt.Errorf("encoding WAV: %w", err)
    }

    if err := encoder.Close(); err != nil {
        return nil, fmt.Errorf("finalizing WAV: %w", err)
    }

    //After writing the WAV file, the file cursor is at the end. This moves it back to 0

    if _, err := tmp.Seek(0, io.SeekStart); err != nil {
        return nil, err
    }

    //This reads the entire temporary WAV file into memory.

    encoded, err := io.ReadAll(tmp)
    if err != nil {
        return nil, fmt.Errorf("reading encoded WAV: %w", err)
    }

    return encoded, nil
}

