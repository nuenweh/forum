document
    .getElementById("registerForm")
    .addEventListener("submit", async (e) => {
        e.preventDefault();
        const name = document.getElementById("name").value.trim();
        const email = document.getElementById("email").value.trim();
        const password = document.getElementById("password").value;
        const confirmPassword =
            document.getElementById("confirmPassword").value;

        const messageBox = document.getElementById("message");
        messageBox.textContent = "";
        messageBox.className = "message";

        // Validation
        const errors = [];
        const emailRegex = /^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$/;

        if (!email) {
            errors.push("no email provided");
        } else if (!emailRegex.test(email)) {
            errors.push("bad email format");
        }

        if (!name) {
            errors.push("no username provided");
        } else if (name.length > 16) {
            errors.push("username must be under 16 characters");
        }

        if (!password) {
            errors.push("no password provided");
        } else if (password.length < 8) {
            errors.push("password must be at least 8 characters");
        }

        if (password !== confirmPassword) {
            errors.push("passwords do not match");
        }

        if (errors.length > 0) {
            messageBox.textContent = `Error: ${errors.join(", ")}`;
            messageBox.classList.add("error");
            return;
        }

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
