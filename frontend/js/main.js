
const sendToServer =  async (event) => {
    event.preventDefault();

    const input = document.getElementById("qrData");
    const data = input.value;

    let payload  = {"site_url": data};

    try {
        const response = await fetch(
            "http://localhost:6478/generate-qrcode",
            {
                method: "POST",
                headers: {
                    "Content-Type": "application/json"
                },
                body: JSON.stringify(payload)
            }
        )


        if(response.ok) {
            const result = await response.json();
            const qrCodeImage = document.getElementById("qrCodeImage");
            qrCodeImage.src = result.objectUrl;
            qrCodeImage.style.display = "block";
        }

    }catch (error) {        
        console.error("Error:", error);
    }

}


const btnForm = document.getElementById("generateBtn");

btnForm.addEventListener("click", sendToServer);