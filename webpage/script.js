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

const analyzeBtn = document.getElementById('analyzeBtn');
const zoomBtn = document.getElementById('zoomToggleBtn');

// FILE SELECTION HANDLING

const MAX_FILE_SIZE = 5 * 1024 * 1024;

function setupFileInput(inputId, infoId) {

    const input = document.getElementById(inputId);
    const info = document.getElementById(infoId);

    input.addEventListener('change', () => {

        const file = input.files[0];

        if (!file) {
            info.textContent = "No file selected";
            return;
        }

        if (file.size > MAX_FILE_SIZE) {

            info.textContent = "ERROR: File exceeds 5MB limit!";
            info.style.color = "#ff4444";

            input.value = "";

            return;
        }

        const fileSize = (file.size / (1024 * 1024)).toFixed(2);

        info.textContent =
            `✓ ${file.name} (${fileSize} MiB)`;

        info.style.color = "#00ff99";

    });
}

// Initialize all three upload inputs

setupFileInput("encodeFile", "encodeFileInfo");
setupFileInput("decodeFile", "decodeFileInfo");
setupFileInput("detectFile", "histogramFileInfo");

//TEXT COMPRESSION INFO

async function showCompressionStats(message) {



    const statsContainer = document.getElementById("compression-stats");

    // Check whether compression was implied by the user (if not don't show stats)

    if (!statsContainer) {
        return;
    }

    const response = await fetch(
        `/compression-stats?msg=${encodeURIComponent(message)}`
    );

    const stats = await response.json();

    document.getElementById("original").textContent =
        stats.originalSize + " bytes";

    document.getElementById("compressed").textContent =
        stats.compressedSize + " bytes";

    document.getElementById("saved").textContent =
        stats.bytesSaved + " bytes";

    document.getElementById("savings").textContent =
        stats.savingsPercent.toFixed(2) + "%";

    document.getElementById("lossless").textContent =
        stats.lossless ? "Yes ✓" : "No ✗";
}

//ENCODE EVENT LISTENER

encodeButton.addEventListener('click', async (event) => {
    event.preventDefault();

    if (fileInputE.files.length === 0) {
        alert("Please select an image first!");
        return;
    }

    if (messageInput.value.trim() === "") {
        alert("Please enter a secret message!");
        return;
    }

     encodeButton.disabled = true;
    encodeButton.textContent = "ENCODING...";

    try {

        await showCompressionStats(messageInput.value);
        const selectedFile = fileInputE.files[0];


        const formData = new FormData();

        formData.append('file', selectedFile);
        formData.append('secretMessage', messageInput.value);
        formData.append('password', passwordInputE.value);

        const response = await fetch('/encode', {
            method: 'POST',
            body: formData
        });

        if (!response.ok) {
            const errorMessage = await response.text();
            throw new Error(errorMessage || "Encoding failed");
        }

        const imageBlob = await response.blob();

        const downloadUrl = URL.createObjectURL(imageBlob);

       const contentDisposition = response.headers.get('Content-Disposition');

let downloadName = 'encoded_steg';

if (contentDisposition) {
    const match = contentDisposition.match(/filename="([^"]+)"/);

    if (match) {
        downloadName = match[1];
    }
}

const link = document.createElement('a');
link.href = downloadUrl;
link.download = downloadName;

document.body.appendChild(link);
link.click();
link.remove();

setTimeout(() => {
    URL.revokeObjectURL(downloadUrl);
}, 1000);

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

    formData.append('file', selectedFile);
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

//Histogram EVENT LISTENER

//Holds the active Chart.js instance so it can be destroyed before drawing a new one.

let histChart = null; 

/* Stores the JSON data received from the backend so the chart can be redrawn 
without re-uploading the file. */

let lastHistData = null;
let isPairZoomed = false;

const channelColors = [
    'rgba(255, 99, 132, 0.7)',
    'rgba(75, 192, 192, 0.7)',
    'rgba(54, 162, 235, 0.7)'
];

document.addEventListener('DOMContentLoaded', () => {
    

    if (analyzeBtn) {
        analyzeBtn.addEventListener('click', handleHistogramAnalysis);
    }

    if (zoomBtn) {
        zoomBtn.addEventListener('click', () => {
            isPairZoomed = !isPairZoomed;
            zoomBtn.textContent = isPairZoomed
                ? '🔍 Show Full Range (0–255)'
                : '🔍 Zoom Pairs (80–120)';
            renderHistogramChart();
        });
    }
});

async function handleHistogramAnalysis() {
    const fileInput = document.getElementById('detectFile');
    const metaText = document.getElementById('histMeta');
    const zoomBtn = document.getElementById('zoomToggleBtn');

    if (!fileInput.files.length) {
        metaText.textContent = '// Error: Please select a PNG, JPEG, or WAV file first.';
        return;
    }

    const formData = new FormData();
  formData.append('file', fileInput.files[0]);

    metaText.textContent = '// Computing histogram...';

    try {
        const res = await fetch('/histogram', {
            method: 'POST',
            body: formData
        });

        if (!res.ok) {
            const errMsg = await res.text();
            metaText.textContent = `// Error: ${errMsg}`;
            return;
        }

        lastHistData = await res.json();
        isPairZoomed = false;
        zoomBtn.style.display = 'inline-block';
        zoomBtn.textContent = '🔍 Zoom Pairs (80–120)';
        metaText.textContent = `// Format: ${lastHistData.file_type.toUpperCase()} | 256-Bin Distribution`;

        renderHistogramChart();
    } catch (err) {
        metaText.textContent = `// Request failed: ${err.message}`;
    }
}

function renderHistogramChart() {
    if (!lastHistData) return;

    const ctx = document.getElementById('histChart').getContext('2d');
    if (histChart) histChart.destroy();

    const start = isPairZoomed ? 80 : 0;
    const end = isPairZoomed ? 120 : 256;
    const labels = Array.from({ length: end - start }, (_, i) => start + i);

    const datasets = lastHistData.labels.map((label, idx) => ({
        label: label,
        data: lastHistData.series[idx].slice(start, end),
        backgroundColor: channelColors[idx % channelColors.length],
        barPercentage: isPairZoomed ? 0.9 : 1.0,
        categoryPercentage: 1.0
    }));

    histChart = new Chart(ctx, {
        type: 'bar',
        data: { labels, datasets },
        options: {
            responsive: true,
            scales: {
                x: {
                    title: {
                        display: true,
                        text: isPairZoomed ? 'Zoomed Bins (Even/Odd Pairs)' : 'Value (0–255)'
                    }
                },
                y: {
                    title: {
                        display: true,
                        text: 'Frequency'
                    }
                }
            }
        }
    });
}