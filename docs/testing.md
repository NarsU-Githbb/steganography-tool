# Testing Info

This markdown features quick answers to some of the kood/Sisu testing criteria so that the testing goes through as smoothly as possible.

Some of the testing requires you to find proper files for testing like png, jpeg & 10x10 pictures. I added some testing files inside: [testfiles](testfiles), but also added some information below about the websites you can find copyright-free wavs for example or different steganography tools you can use for testing.

## The tool successfully applies password-based encryption.

Password encryption/decryption uses a significant amount of RAM (approximately 2 GiB per key derivation) for security reasons.

If you are testing on a low-end computer, you can reduce the memory requirement by opening **password/encryption.go** and changing:

```go
memory := uint32(2 * 1024 * 1024) //2GB RAM used
```

to

```go
memory := uint32(16 * 1024) // 16 MiB
```

## The tool manages cases where the user tries to decode an image that was encoded with a different steganography method. Attempt to decode an image encoded with a different steganography tool and verify the error handling.

While both of my tools lsb methods (lsb matching / substitution) can be decoded in my tool just the same, but if you use some other steganography tool for encoding then it will give you some errors. 

I tested this by using this free steganography tool: https://freetoolonline.com/image-tools/steganography.html

## The tool successfully detects hidden messages in steganographic images.

Rather than implementing automated steganographic detection as originally intended by the platform, I implemented a Histogram Analyzer that allows users to generate & inspect image / audio histograms.

Noticeable changes in the histogram may become visible when embedding a message that is a size of approximately 50% of the image's available embedding capacity.

I chose this approach to make it easier to visualize and compare the effects of two steganographic techniques: **LSB Matching** & **LSB Substitution**, which both are available in my steganography tool. By examining the resulting histograms, you can observe how each method affects the statistical distribution of pixel values & make your own conclusions if steganography was used or not.

## The tool successfully encodes and decodes messages in .wav audio files.

Yes it does! 

You can find a testing file from: https://commons.wikimedia.org/wiki/Category:WAV_files

## The text compression feature allows for longer messages to be embedded compared to uncompressed text.

Text compression is implemented & can be used by running **"go run . -comp"** or **./docker-run.sh -comp**, when starting the application. The UI will present statics that will tell users how much memory they have saved. You can also do manual testing if you want as I left some test code inside **decode-handler.go** that you can use (it prints how many bytes is the message that comes out of steganographic decoding). This feature only works with longer messages that are written in English & it especially doesn't work with Cyrillic or greek alphabet (as the feature will turn some of the most commonly used english words into those alphabets specifically).

## The student can explain the compression algorithm used and its efficiency.

I made a specific text-compression file that can be found in **docs/**

## Student has implemented additional technologies, security enhancements and/or features beyond the core requirements.

* the tool has extra LSB Method (the instructions only wants you to use 1 method)
* Implemented an enhanced password-based encryption system using ChaCha20-Poly1305 for authenticated encryption & Argon2id for secure password-based key derivation. Each encryption operation generates a new, cryptographically random 16-byte salt and a 12-byte nonce (IV), ensuring that encryption keys and nonces are not reused unnecessarily. The user's password and derived encryption key are handled locally and are never transmitted to the carrier file or stored in a server / database. This ensures that the server does not have access to the user's password or encryption key.

## Project runs with a single Docker command or script

This has been implemented as well. Check README for proper instructions!