# What is steganograpgy?

Steganography is the practice of concealing a secret message, file, or image within another ordinary, non-secret file (known as the "cover" file). 

* **Etymology:** The word comes from Greek origins meaning "covered writing."
* **Core Concept:** Unlike encryption, which makes data unreadable, steganography hides the very *existence* of the secret communication. To an outside observer, the file looks completely normal (e.g., a standard photo, audio clip, or text file).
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

I used LSB matching technique, since it's bit more undetectable comparing to lsb mitigation technique...

---

## Steganography vs Encryption? What's the Difference?

While both are methods of protecting information, they serve fundamentally different purposes:

| Feature | Steganography | Encryption |
| :--- | :--- | :--- |
| **Primary Goal** | Hides the **existence** of the message. | Hides the **meaning** of the message. |
| **Appearance** | The file looks like ordinary, innocent data. | The data looks like random, scrambled ciphertext. |
| **Suspicion** | Does not draw immediate suspicion (unless detected). | Immediately signals to anyone that secret information is present. |
| **Analogy** | Writing a secret message in invisible ink inside a grocery list. | Writing a letter in a complex, unbreakable secret code. |


> **Pro-Tip:** In high-security scenarios, users often combine both—they **encrypt** the message first so it's unreadable, and then **steganographically hide** the encrypted file inside an image so no one even knows it's there!

## Efficiency of Encoding & Decoding Algorithms

In this project, the steganography implementation relies primarily on the **Least Significant Bit (LSB)** substitution technique combined with password-based encryption. Below is an analysis of the time and space complexity, as well as the practical performance of the encoding and decoding processes.

### 1. Time Complexity
The time complexity for both encoding and decoding algorithms is **linear**, expressed as **$O(N)$**, where $N$ represents the total number of pixels (or color channels) in the cover image.

* **Encoding Efficiency:** 
  The algorithm iterates through the pixels of the cover image to replace the least significant bits with the bits of the hidden message. Because it needs to visit a proportional number of pixels relative to the message size (or scan sequentially), the execution time scales linearly with the size of the image and the payload.
* **Decoding Efficiency:** 
  Similarly, the decoding process reads the LSBs from the image pixels. If a length header is used (indicating how many bytes to read), decoding stops as soon as the message is fully extracted, making it extremely fast - often completing in milliseconds for standard-sized web images.

### 2. Space (Memory) Complexity

The space complexity is also **$O(N)$**, primarily driven by how the image is handled in memory.

* **RAM Usage:** The program must load the cover image into memory as a pixel matrix or array (using a library like Python's Pillow/PIL). For standard HD or 4K images, this requires a predictable and minimal amount of RAM.
* **Payload Footprint:** The hidden message or encrypted ciphertext adds a negligible memory overhead since text and small files are orders of magnitude smaller than modern digital images.

### 3. Practical Trade-offs & Performance Considerations

* **Lossless vs. Lossy Formats:** 
  * *Lossless formats (like PNG)* preserve exact pixel values, making encoding and decoding 100% efficient and reliable. 
  * *Lossy formats (like JPEG)* compress data by altering pixel values, which destroys LSB data and makes recovery impossible. Therefore, the choice of image format is critical for algorithmic success.
* **Capacity Limits:** 
  There is a direct trade-off between image dimensions and maximum hidden data capacity. While LSB is computationally efficient, hiding a file that is too large for the cover image will either cause an index-out-of-range error or cause noticeable visual degradation (artifacts) in the image.

## What password-based encryption method I used?