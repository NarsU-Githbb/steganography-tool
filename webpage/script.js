const fileInput = document.getElementById('encodeFile');
const messageInput = document.getElementById('secretMessage');

const passwordInput = document.querySelector(
    '#encode .panel input[type="password"]'
);

const encodeButton = document.querySelector(
    '#encode .panel .primary-btn'
);

//ENCODE EVENT LISTENER

encodeButton.addEventListener('submit', async (event) => {
    event.preventDefault();

    if (fileInput.files.length === 0) {
        alert("Please select an image first!");
        return;
    }

    if (messageInput.value.trim() === "") {
        alert("Please enter a secret message!");
        return;
    }

    const selectedFile = fileInput.files[0];

     // Create FormData
    const formData = new FormData();

    formData.append('image', selectedFile);
    formData.append('secretMessage', messageInput.value);
    formData.append('password', passwordInput.value);

    // Show loading state
    encodeButton.disabled = true;
    encodeButton.textContent = "ENCODING...";

    try {

        // Send request to Go encode handler
        const response = await fetch('/encode', {
            method: 'POST',
            body: formData
        });

        if (!response.ok) {
            const errorMessage = await response.text();
            throw new Error(errorMessage || "Encoding failed");
        }

/* Blob (Binary Large Object).

it allows JavaScript to receive your encoded image as a file rather than as ordinary text.*/
      
        const imageBlob = await response.blob();

        //Extract filename from response headers

        const contentDisposition =
            response.headers.get('Content-Disposition');

        let filename = 'invisibit_steg';

        if (contentDisposition) {
            const match = contentDisposition.match(/filename="?([^"]+)"?/);

            if (match) {
                filename = match[1];
            }
        }

        const downloadUrl = URL.createObjectURL(imageBlob);

        const link = document.createElement('a');
        link.href = downloadUrl;
        link.download = filename;

        document.body.appendChild(link);

        // Automatically clicks the link & removes it from the HTML document.

        link.click();
        link.remove();

        URL.revokeObjectURL(downloadUrl);

        alert("Message successfully encoded!");

    } catch (error) {

        console.error("Encoding error:", error);

        alert("Encoding failed: " + error.message);

    } finally {

        encodeButton.disabled = false;
        encodeButton.textContent = "🔒 ENCODE MESSAGE";

    }

});