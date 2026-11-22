# Invisibits - Steganography Software

Invisibits is a web-based steganography application developed in Go. It provides a graphical user interface for hiding messages inside digital media files and extracting them when needed.

The application combines Least Significant Bit (LSB) steganography with password-based encryption, allowing users to conceal the existence of sensitive information while protecting its contents from unauthorized access.

The application uses Go for server-side processing / server-side rendering (SSR) to generate the user interface. It can be deployed using Docker or run locally with Go.

## Project Overview 

Before you get started, you should read this documentation to understand the project & the concepts needed to grasp in order to understand "Why Steganography is a useful technique for cybersecurity"? Also reading the documentation includes answers to some of the testing questions inside kood/Sisu platform

**Concepts:**

[What is Steganography?](docs/steganography.md)

## Prerequisites

Depends on your preferred installation method:

**Docker installation:**

- Docker installed and running.
- No separate Go installation required on the host machine.

**Manual installation:**

- Go version 1.26.0 (or later) installed on your system.
- Git (for cloning the repository).

## Setup Configuration

1. Clone the repository 

```bash
git clone <repository-url>
```

2. Navigate into the project directory:

```bash
cd Invisibits
```

3. Choose one of the installation methods described below.

## Usage Guide

Once the application is running, open it in your web browser using the local address displayed by the application.

The graphical interface allows you to encode and decode hidden messages.

**Encoding:**

1. Select the media file you want to use as the cover file.
2. Enter the message you want to hide.
3. Provide a password to encrypt the message (optional)
4. Select the desired LSB encoding method, if available.
5. Start the encoding process.
6. Download the resulting steganographic file.

**Decoding:**

1. Upload a previously encoded file.
2. Enter the password used during encryption.
3. Start the decoding process.
4. If the password is correct and the embedded data is intact, the original message will be recovered.

**Supported file formats:**

The application supports the following media formats, depending on the encoding and decoding functionality implemented:

* **PNG:** Lossless image format suitable for LSB steganography.
* **JPEG:** Supported where applicable, although lossy compression can destroy embedded LSB information.
* **WAV:** Audio file format for supported audio steganography operations.

> **Important:** For reliable image-based LSB encoding and decoding, PNG is recommended. Recompressing or converting an encoded image into a lossy format such as JPEG may destroy the hidden information.

## How to Install and Run with Docker (Recommended Method)

The project is a Go-based application that has a graphical user interface that is server-side rendered. Docker simplifies deployment by automatically building and packaging the Go application into a lightweight runtime image. No separate Go installation or manual dependency compilation is required on the host machine.

### The repository includes:

* **Dockerfile** - Builds and packages the application.
* **docker-run.sh** - Builds and executes the application using a single command.
* **.dockerignore** - Optimizes the Docker build context.

### Execution:

Make sure Docker is installed and running.

From the project root directory, execute:

```bash
./docker-run.sh 
```

The script automatically builds and starts the application.

Once the container is running, open your browser and navigate to the local URL displayed in the terminal.

## How to Install and Run Manually Using Go

Alternatively, you can run the application directly using Go without Docker.

### 1. Install Dependencies

Inside the project root directory - download & install the required Go modules:


```bash
go mod download
```

### 2. Run the application 

Start the application using:

```bash
go run .
```

Go will compile and execute the application.

Once the server has started, open your browser and navigate to the local address displayed in the terminal.

## LSB Substraction Usage

If you want to use an extra LSB Substraction method, then just run ether:

```bash
./docker-run.sh -subs
```

OR

```bash
go run . -subs
```