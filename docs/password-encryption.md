## Password-based Encryption

The project uses a combination of **Argon2id** and **ChaCha20-Poly1305** to securely encrypt and decrypt the hidden message. This approach ensures that the message cannot be read without the correct password and provides protection against unauthorized modification of the encrypted data.

### 1. Encryption Algorithms Used

Two cryptographic algorithms are used together, each serving a different purpose.

**Argon2id – Password-Based Key Derivation**

Argon2id is a password-based key derivation function (KDF). Its purpose is to transform a user-provided password into a cryptographic key suitable for encryption.

Instead of using the password directly as an encryption key, Argon2id processes it together with a randomly generated salt to derive a secure encryption key.

The salt ensures that identical passwords produce different derived keys, even when the same password is used multiple times. It also protects against precomputed password attacks, such as rainbow tables.

Argon2id is intentionally computationally expensive and memory-intensive, making password-guessing attacks more difficult & cost heavy for malicious hackers.

**ChaCha20-Poly1305 – Authenticated Encryption**

ChaCha20-Poly1305 is an authenticated encryption algorithm with associated data (AEAD).

It combines two cryptographic components:

* **ChaCha20:** A stream cipher that encrypts the original message, making its contents unreadable without the correct encryption key.
* **Poly1305:** A message authentication mechanism that generates an authentication tag to verify that the encrypted data has not been modified.

Together, they provide both confidentiality and integrity. This means that the message remains secret and any unauthorized modification of the ciphertext can be detected during decryption.

### 2. How the Password Is Incorporated

When a user provides a password, it is passed to Argon2id together with a randomly generated salt. Argon2id derives a cryptographic key from these inputs.

The derived key is then used by ChaCha20-Poly1305 to encrypt the original message.

The encryption process can be summarized as follows:

1. The user provides a password.
2. A cryptographically secure random salt is generated.
3. Argon2id combines the password and salt to derive an encryption key.
A unique, randomly generated Initialization Vector (IV), also called a nonce, is created for ChaCha20-Poly1305.
4. ChaCha20-Poly1305 encrypts the original message using the derived key and nonce.
5. Poly1305 generates an authentication tag to protect the integrity of the encrypted data.
6. The resulting encrypted data is stored in the following format:

**Salt || IV || Ciphertext || Authentication Tag**

Where:

* **Salt:** Used by Argon2id to derive the encryption key during decryption.
* **IV (Nonce):** Required by ChaCha20-Poly1305 to reproduce the encryption operation during decryption. It is not secret, but must be unique for each encryption under the same key.
* **Ciphertext:** The encrypted message, which cannot be understood without the correct key.
* **Authentication Tag:** Used to verify the authenticity and integrity of the encrypted message.

The salt, nonce, ciphertext and authentication tag do not need to be secret. Their purpose is to allow the correct decryption process while keeping the actual encryption key and password private.

### 3. Decryption Process

During decoding, the application extracts the encrypted data from the image and separates its components: the salt, IV, ciphertext and authentication tag.

The decryption process follows these steps:

1. The user provides the password used during encryption.
2. The extracted salt and password are passed to Argon2id to derive the same encryption key.
3. The IV, ciphertext, and authentication tag are supplied to ChaCha20-Poly1305.
4. The algorithm verifies the authentication tag before accepting the decrypted message.
5. If authentication succeeds, the original plaintext message is returned.
6. If the password is incorrect or the encrypted data has been modified, authentication fails and decryption returns an error.

This ensures that an incorrect password cannot successfully recover the original message and that unauthorized modifications to the encrypted data are detected.

### 4. Why Argon2id and ChaCha20-Poly1305 Were Chosen

The combination of Argon2id and ChaCha20-Poly1305 was selected because it provides a strong balance between security, performance, and simplicity.

**Argon2id** was chosen because it is specifically designed for password-based key derivation. Its memory-intensive design makes large-scale password guessing more expensive and provides better protection than directly using a password as an encryption key.

**ChaCha20-Poly1305** was selected because it provides authenticated encryption, combining confidentiality and integrity within a single construction. It is also efficient in software implementations and does not require specialized hardware to achieve good performance.

By combining these algorithms, the project ensures that:

* The user's password is never used directly as the encryption key.
* A randomly generated salt makes derived keys unique across encryptions.
* The encrypted message remains confidential.
* Unauthorized modifications to the ciphertext can be detected through authentication.
* The original message can only be recovered when the correct password and intact encrypted data are provided.