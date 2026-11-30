# Static Dictionary-Based Text Compression

The project implements a custom, lossless text compression technique using a predefined static dictionary. The purpose of this feature is to reduce the size of text messages before they are embedded into an image, allowing more information to fit within the available steganographic capacity.

Instead of using traditional compression algorithms such as Gzip or Zlib, the implementation replaces frequently occurring English words, substrings and character sequences with shorter Unicode characters.

## 1. How the Compression Works

The compression algorithm uses a predefined dictionary (wordMap) containing mappings between commonly occurring English words or character sequences and their corresponding Unicode replacement characters.

For example, the dictionary contains mappings such as:

| Original text | Replacement |
|---|---|
| `the` | `л` |
| `and` | `м` |
| `because` | `ю` |
| `understand` | `я` |
| `ing` | `ϣ` |
| `tion` | `ϕ` |

When a message is compressed, the algorithm searches for matching dictionary entries and replaces them with their corresponding Unicode characters.

The implementation uses Go's `strings.Replacer` to perform these substitutions efficiently.

## 2. Longest-Match-First Strategy

Some dictionary entries overlap or are contained within other entries. For example, the dictionary contains both understand and stand.

To avoid shorter entries being prioritised over longer ones, the dictionary keys are sorted by length in descending order during initialisation.

This ensures that longer matching sequences are prioritised during replacement.

For example, understand is considered before stand, allowing the algorithm to replace the entire word with a single Unicode character rather than replacing only part of it.

## 3. Unicode Replacement Characters

The compression dictionary uses characters from multiple Unicode character sets, including Cyrillic, Greek and Japanese Katakana.

These characters act as compact replacement tokens for frequently occurring English words and character sequences.

Using individual Unicode characters allows multiple original characters to be represented by a single replacement character.

This can reduce the number of bytes required to represent common text sequences, although the actual byte savings depend on UTF-8 encoding and the content of the original message.

## 4. Decompression Process

Decompression reverses the compression process using a second `strings.Replacer`.

A reverse dictionary is generated during initialisation, mapping each Unicode replacement character back to its original word or character sequence.

When decompression is performed, the algorithm replaces each recognised Unicode token with its corresponding original text.

The dictionary also checks that every replacement token is unique. Duplicate tokens would make reverse substitution ambiguous, potentially preventing the original message from being reconstructed correctly.

Because the same static dictionary is used for both compression and decompression, no additional dictionary needs to be stored alongside the compressed message.

## 5. Compression Statistics

The implementation includes a CompressionStats function that measures the effectiveness of compression.

It calculates the following values:

* **Original Size:** The size of the original message in bytes.
* **Compressed Size:** The size of the message after dictionary substitutions.
* **Bytes Saved:** The difference between the original and compressed sizes.
* **Savings Percentage:** The percentage reduction in message size.
* **Lossless:** Indicates whether decompressing the compressed message produces exactly the original byte sequence.

The compression percentage is calculated using:

$$
\text{Savings} =
\frac{\text{Original Size}-\text{Compressed Size}}
{\text{Original Size}}\times 100
$$

The implementation also verifies losslessness by decompressing the compressed message and comparing the resulting bytes against the original input.

### 6. Time Complexity Analysis

The static dictionary compression implementation is designed to minimise computational overhead by using a predefined dictionary.

The dictionary is constructed once during package initialisation. Its entries are sorted by length in descending order to prioritise longer matches over shorter ones.

**Dictionary Initialisation**

During initialisation, the algorithm performs the following operations:

1. Extracts all dictionary keys from `wordMap`.
2. Sorts the keys by length in descending order.
3. Generates the compression and decompression replacement pairs.
4. Creates two `strings.Replacer` instances.

Sorting the dictionary entries has a time complexity of:

$$
O(D \log D)
$$

Where `D` represents the number of entries in the dictionary.

Since the dictionary is predefined and initialised only once, this overhead is not repeated for every message.

**Compression and Decompression**

Both compression and decompression use Go's `strings.Replacer` to perform multiple string substitutions.

Let:

- `N` represent the original message length in bytes.
- `D` represent the number of dictionary entries.
- `C` represent the resulting compressed message length in bytes.

The replacement operations have implementation-dependent complexity. Go's `strings.Replacer` uses optimised internal replacement strategies, so it is not necessary to perform a separate full scan for every dictionary entry.

With a fixed dictionary, compression and decompression are approximately linear in the input and output sizes:

$$
O(N + C)
$$

For decompression, the corresponding complexity is approximately:

$$
O(C + N)
$$

Since the dictionary size is fixed, its construction does not significantly affect the complexity of individual compression operations.

**Overall Complexity**

The dictionary is initialised once, while subsequent compression and decompression operations process individual messages.

Consequently, the implementation provides relatively low computational overhead and is suitable for compressing text messages before steganographic embedding.

### 7. Compression Ratio and Efficiency

The effectiveness of the compression algorithm depends on how frequently the original message contains words and character sequences included in the predefined dictionary.

Frequently occurring entries can be replaced with shorter Unicode characters, reducing the number of bytes required to represent the message.

However, the compression algorithm does not guarantee that every message will become smaller. Messages containing uncommon words, random characters or Unicode symbols may achieve limited compression or even increase in size.

**Impact on Steganographic Capacity**

Reducing the message size allows more information to fit within the available embedding capacity of the cover image.

Since the implementation embeds encrypted message data into image colour channels, reducing the payload size can also reduce the number of colour channels that need to be modified.

This makes compression particularly useful when embedding larger text messages into images with limited capacity.

However, compression effectiveness depends on the message content, and the actual savings should be measured rather than assumed.

### 8. Comparison with Standard Compression Algorithms

The project uses a custom static dictionary-based compression technique rather than an established general-purpose compression algorithm.

To understand the advantages and limitations of this approach, it is useful to compare it with Huffman coding and Lempel-Ziv-Welch (LZW).

**Static Dictionary-Based Compression**

The implemented algorithm uses a predefined dictionary containing frequently occurring English words and character sequences.

Each matching entry is replaced with a corresponding Unicode character.

Its main advantage is simplicity. The dictionary does not need to be generated dynamically and both compression and decompression can use the same predefined mappings.  

However, its effectiveness depends heavily on the vocabulary and patterns found in the original message.

**Huffman Coding**

Huffman coding is a lossless compression algorithm that assigns variable-length binary codes to individual symbols based on their frequency.

Frequently occurring symbols receive shorter binary codes, while less common symbols receive longer codes.

Unlike the project's static dictionary, Huffman coding adapts its encoding to the frequency distribution of the input data.

Its main advantages include its ability to compress different types of data without relying on a predefined vocabulary.

However, Huffman coding requires frequency analysis and tree construction. Depending on the implementation, additional information describing the coding tree may also need to be stored or transmitted.

**Lempel-Ziv-Welch (LZW)**

LZW is a lossless dictionary-based compression algorithm that dynamically builds a dictionary of repeated character sequences while processing the input.

Instead of relying on predefined English words, it identifies recurring patterns and assigns dictionary codes to them.

This makes LZW more adaptable to different types of input, including text containing repeated sequences that are not known in advance.

However, it requires additional dictionary management during compression and decompression.

**Comparison Table**

| Feature | Static Dictionary | Huffman Coding | LZW |
|---|---|---|---|
| Compression method | Predefined substitutions | Variable-length binary codes | Dynamic dictionary |
| Dictionary | Static | Frequency-based tree | Generated dynamically |
| Adapts to input | No | Yes | Yes |
| Computational overhead | Low | Tree construction and encoding | Dictionary management |
| Requires predefined vocabulary | Yes | No | No |
| Handles arbitrary text patterns | Limited | Yes | Yes |
| Lossless compression | Intended, with token restrictions | Yes | Yes |

**Why a Static Dictionary Was Chosen**

Mainly, because the code is very simple so it's easy to explain it line by line if necessary (low computational overhead is a plus as well).

The dictionary is created once during initialisation, meaning that compression does not require frequency analysis, tree construction or dynamic dictionary generation.

Another advantage is that the dictionary does not need to be included in the embedded payload, provided that the same dictionary is available during decompression.

This reduces implementation complexity and makes the compression process relatively straightforward to integrate with the existing steganography pipeline.

For this project, the primary objective is learning instead of making the most optimal thing anyway & as I didn't have much time to code / figure out more complex text-compression algorithm like huffman - I thought this will do & I'll come back later if I want to change it Huffman, when I have more time. 
