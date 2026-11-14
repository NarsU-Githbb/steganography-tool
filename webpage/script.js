const fileInputE = document.getElementById('encodeFile');
const fileInputD = document.getElementById('decodeFile');
const messageInput = document.getElementById('secretMessage');
const messageOutput = document.querySelector(
    '#decode .panel .message-output'
);

const passwordInputE = document.querySelector(
    '#encode .panel input[type="password"]'
);

const passwordInputD = document.querySelector(
    '#decode .panel input[type="password"]'
);

const encodeButton = document.querySelector(
    '#encode .panel .primary-btn'
);

const decodeButton = document.querySelector(
    '#decode .panel .primary-btn'
);

const downloadButton = document.querySelector(
    '#decode .panel .secondary-btn'
);


//ENCODE EVENT LISTENER

encodeButton.addEventListener('submit', async (event) => {
    event.preventDefault();

    if (fileInputE.files.length === 0) {
        alert("Please select an image first!");
        return;
    }

    if (messageInput.value.trim() === "") {
        alert("Please enter a secret message!");
        return;
    }

    const selectedFile = fileInputE.files[0];

     // Create FormData
    const formData = new FormData();

    formData.append('image', selectedFile);
    formData.append('secretMessage', messageInput.value);
    formData.append('password', passwordInputE.value);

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


//DECODE EVENT LISTENER

let decodedMessage = '';

decodeButton.addEventListener('click', async (event) => {
    event.preventDefault();

    if (fileInputD.files.length === 0) {
        alert("Please select an image first!");
        return;
    }

    const selectedFile = fileInputD.files[0];

    
    const formData = new FormData();

    formData.append('image', selectedFile);
    formData.append('password', passwordInputD.value);

    
    decodedMessage = '';
    downloadButton.disabled = true;
    messageOutput.textContent = '// Decoding message...';

   decodeButton.disabled = true;
    decodeButton.textContent = "DECODING...";

 try {

        const response = await fetch('/decode', {
            method: 'POST',
            body: formData
        });

        if (!response.ok) {
            const errorMessage = await response.text();
            throw new Error(errorMessage || "Decoding failed");
        }

  const hiddenMessage = await response.text();
      decodedMessage = hiddenMessage
       messageOutput.textContent = decodedMessage;

downloadButton.disabled = false;

alert("Message successfully decoded!");

    } catch (error) {

        console.error("Decoding error:", error);

        decodedMessage = '';

        messageOutput.textContent =
            "// Decoding failed: " + error.message;

        downloadButton.disabled = true;

        alert("Decoding failed: " + error.message);


 } finally {

        decodeButton.disabled = false;
        decodeButton.textContent = "🔓 DECODE MESSAGE";

    }

        });

// DOWNLOAD DECODED MESSAGE

downloadButton.addEventListener('click', (event) => {

    event.preventDefault();

    if (!decodedMessage) {
        alert("No decoded message available!");
        return;
    }

    const textBlob = new Blob(
        [decodedMessage],
        { type: 'text/plain;charset=utf-8' }
    );

    const downloadUrl = URL.createObjectURL(textBlob);

    const link = document.createElement('a');

    link.href = downloadUrl;
    link.download = 'invisibit_decoded_message.txt';

    document.body.appendChild(link);

    link.click();
    link.remove();

    URL.revokeObjectURL(downloadUrl);

});

