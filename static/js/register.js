document
    .getElementById("registerForm")
    .addEventListener("submit", async (e) => {
        e.preventDefault();
        const name = document.getElementById("name").value.trim();
        const email = document.getElementById("email").value.trim();
        const password = document.getElementById("password").value;

        const messageBox = document.getElementById("message");
        messageBox.textContent = "";
        messageBox.className = "message";

        try {
            const response = await fetch("/register", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ name, email, password }),
            });

            if (!response.ok) {
                const text = await response.text();
                throw new Error(text || `HTTP ${response.status}`);
            }

            const data = await response.json();
            localStorage.setItem("username", data.name);
            localStorage.setItem("email", data.email);
            localStorage.setItem("userID", data.userID);

            window.location.href = "/";
        } catch (err) {
            messageBox.textContent = `Error: ${err.message}`;
            messageBox.classList.add("error");
        }
    });
