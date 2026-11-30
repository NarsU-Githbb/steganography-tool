# What is Steganography?

Steganography is the practice of concealing a secret message, file or image within another ordinary, non-secret file (known as the "cover" or "carrier" file). 

* **Etymology:** The word comes from Greek origins meaning "covered writing."
* **Core Concept:** Unlike encryption, which makes data unreadable, steganography hides the very *existence* of the secret communication. To an outside observer, the file looks completely normal (e.g., a standard photo, audio clip or text file).
* **Common Media Types:** 
  * **Images:** Hiding data in pixel color values (Least Significant Bit).
  * **Audio:** Embedding frequencies or silent gaps with hidden data.
  * **Video & Text:** Modifying frame timing or hidden whitespace.

## What is it's relation to digital forensics? 

Digital forensics plays a crucial role in detecting and analyzing steganography, especially in cybersecurity investigations and criminal cases where hidden communication is suspected.

* **Steganalysis:** This is the branch of digital forensics dedicated to detecting the presence of hidden information.
* **Forensic Techniques:**
  * **Statistical Analysis:** Checking files for anomalies in data distribution, noise, or entropy (randomness) that wouldn't normally appear in a standard photo or audio file.
  * **Visual Inspection:** Using tools to amplify certain color channels or contrast to reveal hidden watermarks or artifacts.
  * **Hash Comparison:** Comparing file signatures and metadata against known original versions.

## Steganography vs Encryption? What's the Difference?

While both are methods of protecting information, they serve fundamentally different purposes:

| Feature | Steganography | Encryption |
| :--- | :--- | :--- |
| **Primary Goal** | Hides the **existence** of the message. | Hides the **meaning** of the message. |
| **Appearance** | The file looks like ordinary, innocent data. | The data looks like random, scrambled ciphertext. |
| **Suspicion** | Does not draw immediate suspicion (unless detected). | Immediately signals to anyone that secret information is present. |
| **Analogy** | Writing a secret message in invisible ink inside a grocery list. | Writing a letter in a complex, unbreakable secret code. |


> **Pro-Tip:** In high-security scenarios, users often combine both. They **encrypt** the message first so it's unreadable and then **steganographically hide** the encrypted file inside an image so no one even knows it's there!

## What is a LSB (Least Significant Bit) techinique? 

The Least Significant Bit (LSB) technique is one of the most common and simplest methods used for image steganography.

* **How it Works:** In digital images, every pixel is made up of color channels (like Red, Green, and Blue), usually represented by 8 bits (e.g., binary `11010101`). 
* **The "Least Significant" Bit:** The rightmost bit has the smallest value impact on the overall pixel color. Changing the LSB from a `0` to a `1` changes the color shade so slightly that the human eye cannot detect the difference.
* **Process:** 
  1. The secret message is converted into binary.
  2. The algorithm replaces the LSBs of the cover image's pixels with the bits of the secret message.
  3. The resulting image looks identical to the original, but now carries hidden payload data.


## What is the magic header?

The magic header is a 10-byte prefix that helps the program identify the payload, determine how to process it & know when to stop decoding. The actual message payload begins immediately after the header at byte position 10.

### 1. Magic identifier

* **Position:** 0–3
* **Size:** 4 bytes
* **Content:** `"INVB"` (ASCII: `0x49 0x4E 0x56 0x42`)
* **Purpose:** Identifies the payload as belonging to this tool.


### 2. Format version

* **Position:** 4
* **Size:** 1 byte
* **Content:** `0x01` (unsigned 8-bit integer)
* **Purpose:** Allows backward-compatible changes to the payload format in future versions.


### 3. Encryption flag

* **Position:** 5
* **Size:** 1 byte
* **Content:** `0x00` (unencrypted) or `0x01` (password-encrypted)
* **Purpose:** Indicates whether the payload requires decryption before reading.

### 4. Message length

* **Position:** 6–9
* **Size:** 4 bytes
* **Content:** Big-endian unsigned 32-bit integer (`uint32`)
* **Purpose:** Stores the length of the payload in bytes following the header.

## Efficiency of Encoding & Decoding Algorithms

The steganography implementation in this project uses two Least Significant Bit (LSB) techniques: **LSB Substitution** and **LSB Matching**. Both techniques embed encrypted message data into the RGB color channels of a PNG image. This section analyses their time and space complexity, as well as their practical performance.

## Time Complexity

The worst-case time complexity of both encoding algorithms is linear, expressed as $O(N)$, where $N$ represents the total number of pixels in the cover image.

Each pixel contains three color channels (Red, Green & Blue) and the algorithms process these channels individually. Since the number of channels per pixel is constant, processing the entire image has linear complexity.

### LSB Matching Encoding (Default Method)
The matching algorithm compares the existing least significant bit with the secret message bit. If they differ, the original channel value is modified by either $+1$ or $-1$. The direction of modification is selected using cryptographically secure random number generation. This introduces additional computational overhead compared with LSB Substitution.

### LSB Substitution Encoding (Extra Feature)
The substitution algorithm directly replaces the least significant bit of each RGB channel using bitwise operations. This makes the encoding process computationally inexpensive, as each modification requires only basic bitwise operations.

### Decoding Efficiency
Both LSB Substitution and LSB Matching use the same decoding implementation because both techniques store the secret message in the least significant bits of the RGB color channels.

The decoder iterates through the image pixels, extracts the LSB from each RGB channel and reconstructs the original message byte by byte. It checks each reconstructed byte for a the magic header and stops extracting data once the header has been encountered.

The decoding time complexity is $O(K)$, where $K$ represents the number of color channels examined before the message terminator is found. In the worst case, the decoder may need to examine the entire image, resulting in $O(N)$ time complexity, where $N$ represents the total number of pixels.

### Decoding Memory Usage
The decoder stores the extracted bits in a slice while simultaneously reconstructing individual bytes to check for the null terminator. Consequently, its memory usage is proportional to the number of extracted bits, giving it a space complexity of $O(K)$, where $K$ is the number of extracted bits. In the worst case, this becomes $O(N)$.

## Space (Memory) Complexity

The space complexity is $O(N + M)$, where:
*   $N$ represents the total number of pixels in the image.
*   $M$ represents the number of bits in the message being embedded.

Since the message cannot exceed the image's embedding capacity, the overall space complexity can be expressed as $O(N)$.

### Image Processing

The implementation uses Go's `image.NRGBA` representation to process individual color channels. When necessary, the original image is converted into this format. A separate output image is also allocated to store the modified pixel values.

Consequently, memory usage is primarily determined by the dimensions of the cover image, as multiple image representations and the resulting PNG buffer may temporarily exist in memory.

### PNG Capacity Limits

The implementation embeds one bit into each RGB color channel, providing a theoretical capacity of three bits per pixel.

The maximum embedding capacity is therefore:

$$\text{Capacity} = \frac{3 \times W \times H}{8}$$

Where:
*   $W$ represents image width.
*   $H$ represents image height.
*   The result is expressed in bytes.

The magic header also occupies ten bits of this capacity. If the message exceeds the available capacity, the encoding functions return an error rather than producing a valid encoded image.

### JPEG Steganography

The Project also supports hiding messages inside JPEG images. Unlike PNG steganography, which directly modifies RGB colour channels, JPEG steganography operates on the frequency coefficients generated during JPEG compression.

JPEG uses a compression process based on the Discrete Cosine Transform (DCT). This transforms image data into frequency information, allowing the compression algorithm to discard less important visual details.

The implementation takes advantage of this process by embedding secret message bits into the least significant bits of non-zero AC coefficients.

### JPEG Processing Pipeline

The embedding process follows these stages:

1. **Colour Space Conversion & Blocking:** The original RGB image is converted into the YCbCr colour space and divided into individual 8×8 pixel blocks.

2. **Discrete Cosine Transform (DCT):** Each 8×8 block is transformed into frequency coefficients, representing different levels of image detail.

3. **Quantization:** The frequency coefficients are divided by a quantization table and rounded to integer values. This is the lossy stage of JPEG compression, where less visually significant information is discarded.

4. **Steganography Embedding:** The least significant bits of selected non-zero AC coefficients are modified to store the secret message.

### Why Non-Zero AC Coefficients?

JPEG coefficients represent different frequency components within an image block.

- **DC coefficients:** Represent the average intensity of an 8×8 block.
- **AC coefficients:** Represent variations and details within the block.

The implementation modifies the least significant bits of non-zero AC coefficients rather than directly modifying pixel colour values.

This allows hidden information to be embedded within the JPEG frequency domain while avoiding modifications to the DC coefficients.

### JPEG vs PNG Steganography

The two approaches differ in how and where secret information is embedded.

| Feature | PNG Steganography | JPEG Steganography |
|---|---|---|
| Embedding domain | Spatial domain | Frequency domain |
| Data representation | RGB colour channels | DCT coefficients |
| Embedding method | LSB Substitution / Matching | LSB modification of non-zero AC coefficients |
| Compression | Lossless | Lossy |
| Main advantage | Reliable extraction without pixel loss | Works directly within JPEG frequency coefficients |

An important distinction is that JPEG is a lossy format. Recompressing a JPEG image can modify its quantised DCT coefficients and potentially destroy embedded information.

Therefore, the JPEG embedding process must preserve the modified coefficients when producing the final image.

## WAV Steganography

In addition to image-based steganography, the project supports hiding secret messages inside WAV audio files. Unlike PNG and JPEG steganography, which operate on image pixels or frequency coefficients, WAV steganography embeds information within digital audio samples. 

WAV files commonly store uncompressed audio using **Pulse Code Modulation (PCM)**. Each audio sample represents the amplitude of the sound at a particular moment and is typically stored using 16 or 24 bits. The WAV steganography implementation in this program **ONLY** supports 16-bit PCM WAV files.

### How WAV LSB Steganography Works

The implementation uses the **Least Significant Bit (LSB)** technique to embed secret message data into audio samples. The embedding process works as follows:

1. **Audio Processing:** The WAV file is loaded and its audio sample data is accessed.
2. **Message Conversion:** The secret message, including the magic header, is converted into binary.
3. **Bit Embedding:** The least significant bit of each audio sample is replaced with a corresponding message bit.
4. **Audio Reconstruction:** The modified samples are written into a new WAV file.


### Decoding

Decoding follows the reverse process:
* The program reads the audio samples, extracts their least significant bits, and reconstructs the original embedded bytes.
* The decoder validates the magic header and uses the stored payload length to determine how many bytes to extract.

### Performance and Audio Quality

WAV LSB steganography has a time complexity of $O(S)$, where $S$ represents the number of audio samples processed. Its embedding capacity depends on the number of available samples and the number of bits modified per sample. 

When one bit is embedded per sample, the theoretical capacity is:

$$\text{Capacity} = \frac{S}{8}$$

Where $S$ is the number of audio samples and the result is expressed in bytes.

Modifying only the least significant bit introduces minimal changes to individual sample amplitudes. However, embedding large amounts of data can introduce detectable statistical patterns, even when the modifications are not perceptible to human listeners.

> **Important Limitation:** WAV LSB steganography is sensitive to audio processing. Operations such as resampling, changing bit depth, normalization, or lossy compression can modify the audio samples and destroy the hidden information.

## Histogram Analyzer

The program also features a histogram analyzer that visualises the distribution of pixel intensity values across an image's colour channels (Red, Green, and Blue) or sample amplitude values across audio channels (such as WAV files). This allows users to inspect an image's colour distribution or an audio file's amplitude profile to identify potential anomalies or unusual patterns. 

The histogram is also useful when analysing steganographic modifications, as embedding hidden data may introduce subtle changes to pixel values or audio samples that are not necessarily visible to the human eye or audible to the human ear.