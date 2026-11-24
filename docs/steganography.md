Stuff still needed to be written:

-Write something about jpeg steg 
-Huffman coding??
-magic header??


# What is steganography?

Steganography is the practice of concealing a secret message, file or image within another ordinary, non-secret file (known as the "cover" file). 

* **Etymology:** The word comes from Greek origins meaning "covered writing."
* **Core Concept:** Unlike encryption, which makes data unreadable, steganography hides the very *existence* of the secret communication. To an outside observer, the file looks completely normal (e.g., a standard photo, audio clip or text file).
* **Common Media Types:** 
  * **Images:** Hiding data in pixel color values (Least Significant Bit).
  * **Audio:** Embedding frequencies or silent gaps with hidden data.
  * **Video & Text:** Modifying frame timing or hidden whitespace.

---

## What is it's relation to digital forensics? 

Digital forensics plays a crucial role in detecting and analyzing steganography, especially in cybersecurity investigations and criminal cases where hidden communication is suspected.

* **Steganalysis:** This is the branch of digital forensics dedicated to detecting the presence of hidden information.
* **Forensic Techniques:**
  * **Statistical Analysis:** Checking files for anomalies in data distribution, noise, or entropy (randomness) that wouldn't normally appear in a standard photo or audio file.
  * **Visual Inspection:** Using tools to amplify certain color channels or contrast to reveal hidden watermarks or artifacts.
  * **Hash Comparison:** Comparing file signatures and metadata against known original versions.

---

## What LSB (Least Significant Bit) techinique? 

The Least Significant Bit (LSB) technique is one of the most common and simplest methods used for image steganography.

* **How it Works:** In digital images, every pixel is made up of color channels (like Red, Green, and Blue), usually represented by 8 bits (e.g., binary `11010101`). 
* **The "Least Significant" Bit:** The rightmost bit has the smallest value impact on the overall pixel color. Changing the LSB from a `0` to a `1` changes the color shade so slightly that the human eye cannot detect the difference.
* **Process:** 
  1. The secret message is converted into binary.
  2. The algorithm replaces the LSBs of the cover image's pixels with the bits of the secret message.
  3. The resulting image looks identical to the original, but now carries hidden payload data.

---

## Steganography vs Encryption? What's the Difference?

While both are methods of protecting information, they serve fundamentally different purposes:

| Feature | Steganography | Encryption |
| :--- | :--- | :--- |
| **Primary Goal** | Hides the **existence** of the message. | Hides the **meaning** of the message. |
| **Appearance** | The file looks like ordinary, innocent data. | The data looks like random, scrambled ciphertext. |
| **Suspicion** | Does not draw immediate suspicion (unless detected). | Immediately signals to anyone that secret information is present. |
| **Analogy** | Writing a secret message in invisible ink inside a grocery list. | Writing a letter in a complex, unbreakable secret code. |


> **Pro-Tip:** In high-security scenarios, users often combine both—they **encrypt** the message first so it's unreadable and then **steganographically hide** the encrypted file inside an image so no one even knows it's there!

## Efficiency of Encoding & Decoding Algorithms

The steganography implementation in this project uses two Least Significant Bit (LSB) techniques: **LSB Substitution** and **LSB Matching**. Both techniques embed encrypted message data into the RGB color channels of a PNG image. This section analyses their time and space complexity, as well as their practical performance.

---

## 1. Time Complexity

The worst-case time complexity of both encoding algorithms is linear, expressed as $O(N)$, where $N$ represents the total number of pixels in the cover image.

Each pixel contains three color channels (Red, Green & Blue) and the algorithms process these channels individually. Since the number of channels per pixel is constant, processing the entire image has linear complexity.

### LSB Matching Encoding (Default Method)
The matching algorithm compares the existing least significant bit with the secret message bit. If they differ, the original channel value is modified by either $+1$ or $-1$. The direction of modification is selected using cryptographically secure random number generation. This introduces additional computational overhead compared with LSB Substitution.

### LSB Substitution Encoding (Extra Feature)
The substitution algorithm directly replaces the least significant bit of each RGB channel using bitwise operations. This makes the encoding process computationally inexpensive, as each modification requires only basic bitwise operations.

### Decoding Efficiency
Both LSB Substitution and LSB Matching use the same decoding implementation because both techniques store the secret message in the least significant bits of the RGB color channels.

The decoder iterates through the image pixels, extracts the LSB from each RGB channel and reconstructs the original message byte by byte. It checks each reconstructed byte for a null terminator (`\x00`) and stops extracting data once the terminator is encountered.

The decoding time complexity is $O(K)$, where $K$ represents the number of color channels examined before the message terminator is found. In the worst case, the decoder may need to examine the entire image, resulting in $O(N)$ time complexity, where $N$ represents the total number of pixels.

### Decoding Memory Usage
The decoder stores the extracted bits in a slice while simultaneously reconstructing individual bytes to check for the null terminator. Consequently, its memory usage is proportional to the number of extracted bits, giving it a space complexity of $O(K)$, where $K$ is the number of extracted bits. In the worst case, this becomes $O(N)$.

---

## 2. Space (Memory) Complexity

The space complexity is $O(N + M)$, where:
*   $N$ represents the total number of pixels in the image.
*   $M$ represents the number of bits in the message being embedded.

Since the message cannot exceed the image's embedding capacity, the overall space complexity can be expressed as $O(N)$.

### Image Processing
The implementation uses Go's `image.NRGBA` representation to process individual color channels. When necessary, the original image is converted into this format. A separate output image is also allocated to store the modified pixel values.

Consequently, memory usage is primarily determined by the dimensions of the cover image, as multiple image representations and the resulting PNG buffer may temporarily exist in memory.

### Payload Footprint
The message is converted into a slice of individual bits before embedding. This introduces additional memory usage proportional to the message length. A null terminator is also appended to identify the end of the embedded message.

---

## 3. Practical Trade-offs & Performance Considerations

### LSB Matching vs. LSB Substitution
LSB Substitution offers lower computational overhead because it directly modifies the least significant bit using bitwise operations. LSB Matching requires additional random number generation and modifies pixel values by either increasing or decreasing them by one.

Although both techniques have the same asymptotic time complexity, their computational costs differ.

### Lossless vs. Lossy Formats
The implementation uses PNG images, which employ lossless compression. This preserves the modified RGB channel values and allows the embedded message to be recovered reliably.

Lossy formats such as JPEG alter pixel values during compression, potentially destroying the embedded information. Therefore, maintaining the image in a lossless format is essential for reliable decoding.

### JPEG 

However, the program does have jpeg steg....

[Cover Image] 
      │
      ▼
1. Color Space & Blocking ──► Convert RGB to YCbCr & split into 8×8 pixel blocks
      │
      ▼
2. Discrete Cosine Transform (DCT) ──► Turn 8×8 pixels into 8×8 frequency waves
      │
      ▼
3. Quantization (LOSSY) ──► Divide by Quantization Table & round to integers
      │
      ▼
4. ★ STEGANOGRAPHY EMBEDDING ★ ──► Modify LSBs of non-zero AC coefficients
      │
      ▼
5. Entropy Coding (LOSSLESS) ──► Run-Length & Huffman encoding into final

### Capacity Limits
The implementation embeds one bit into each RGB color channel, providing a theoretical capacity of three bits per pixel.

The maximum embedding capacity is therefore:

$$\text{Capacity} = \frac{3 \times W \times H}{8}$$

Where:
*   $W$ represents image width.
*   $H$ represents image height.
*   The result is expressed in bytes.

The null terminator also occupies eight bits of this capacity. If the message exceeds the available capacity, the encoding functions return an error rather than producing a valid encoded image.

### Visual Quality
LSB Substitution changes a channel value by at most one, while LSB Matching also changes channel values by at most one. Consequently, both methods introduce relatively small individual pixel modifications.

However, the visual and statistical effects of these modifications can differ, particularly when considering the detectability of hidden information.

## What password-based encryption method I used?

The project uses a combination of Argon2id and ChaCha20-Poly1305 to securely encrypt and decrypt the hidden message. This approach ensures that the message cannot be read without the correct password and provides protection against unauthorized modification of the encrypted data.

### 1. Encryption Algorithms Used
Two cryptographic algorithms are used together, each serving a different purpose.

**Argon2 – Password-Based Key Derivation**

Argon2 is a password-based key derivation function (KDF). Its purpose is to transform a user-provided password into a cryptographic key suitable for encryption.

Instead of using the password directly as an encryption key, Argon2 processes it together with a randomly generated salt to derive a secure encryption key.

The salt ensures that identical passwords produce different derived keys, even when the same password is used multiple times. It also protects against precomputed password attacks, such as rainbow tables.

Argon2 is intentionally computationally expensive and memory-intensive, making password-guessing attacks more difficult.

**ChaCha20-Poly1305 – Authenticated Encryption**

ChaCha20-Poly1305 is an authenticated encryption algorithm with associated data (AEAD).

It combines two cryptographic components:

* **ChaCha20:** A stream cipher that encrypts the original message, making its contents unreadable without the correct encryption key.
* **Poly1305:** A message authentication mechanism that generates an authentication tag to verify that the encrypted data has not been modified.

Together, they provide both confidentiality and integrity. This means that the message remains secret and any unauthorized modification of the ciphertext can be detected during decryption.

### 2. How the Password Is Incorporated

When a user provides a password, it is passed to Argon2 together with a randomly generated salt. Argon2 derives a cryptographic key from these inputs.

The derived key is then used by ChaCha20-Poly1305 to encrypt the original message.

The encryption process can be summarized as follows:

1. The user provides a password.
2. A cryptographically secure random salt is generated.
3. Argon2 combines the password and salt to derive an encryption key.
A unique, randomly generated Initialization Vector (IV), also called a nonce, is created for ChaCha20-Poly1305.
4. ChaCha20-Poly1305 encrypts the original message using the derived key and nonce.
5. Poly1305 generates an authentication tag to protect the integrity of the encrypted data.
6. The resulting encrypted data is stored in the following format:

**Salt || IV || Ciphertext || Authentication Tag**

Where:

* **Salt:** Used by Argon2 to derive the encryption key during decryption.
* **IV (Nonce):** Required by ChaCha20-Poly1305 to reproduce the encryption operation during decryption. It is not secret, but must be unique for each encryption under the same key.
* **Ciphertext:** The encrypted message, which cannot be understood without the correct key.
* **Authentication Tag:** Used to verify the authenticity and integrity of the encrypted message.

The salt, nonce, ciphertext and authentication tag do not need to be secret. Their purpose is to allow the correct decryption process while keeping the actual encryption key and password private.

### 3. Decryption Process

During decoding, the application extracts the encrypted data from the image and separates its components: the salt, IV, ciphertext and authentication tag.

The decryption process follows these steps:

1. The user provides the password used during encryption.
2. The extracted salt and password are passed to Argon2 to derive the same encryption key.
3. The IV, ciphertext, and authentication tag are supplied to ChaCha20-Poly1305.
4. The algorithm verifies the authentication tag before accepting the decrypted message.
5. If authentication succeeds, the original plaintext message is returned.
6. If the password is incorrect or the encrypted data has been modified, authentication fails and decryption returns an error.

This ensures that an incorrect password cannot successfully recover the original message and that unauthorized modifications to the encrypted data are detected.

### 4. Why Argon2 and ChaCha20-Poly1305 Were Chosen

The combination of Argon2 and ChaCha20-Poly1305 was selected because it provides a strong balance between security, performance, and simplicity.

**Argon2** was chosen because it is specifically designed for password-based key derivation. Its memory-intensive design makes large-scale password guessing more expensive and provides better protection than directly using a password as an encryption key.

**ChaCha20-Poly1305** was selected because it provides authenticated encryption, combining confidentiality and integrity within a single construction. It is also efficient in software implementations and does not require specialized hardware to achieve good performance.

By combining these algorithms, the project ensures that:

* The user's password is never used directly as the encryption key.
* A randomly generated salt makes derived keys unique across encryptions.
* The encrypted message remains confidential.
* Unauthorized modifications to the ciphertext can be detected through authentication.
* The original message can only be recovered when the correct password and intact encrypted data are provided.