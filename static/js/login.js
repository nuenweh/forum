document.getElementById("login-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const nameOrEmail = document.getElementById("username").value.trim();
    const password = document.getElementById("password").value;
    const errorMsg = document.getElementById("error-msg");

    errorMsg.textContent = "";

    try {
        const res = await fetch("/login", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            credentials: "include", // important for cookies
            body: JSON.stringify({
                name: nameOrEmail,
                email: nameOrEmail,
                password,
            }),
        });

        if (!res.ok) {
            const text = await res.text();
            errorMsg.textContent = text || "Login failed.";
            return;
        }

        const data = await res.json();
        localStorage.setItem("username", data.name);
        localStorage.setItem("email", data.email);
        localStorage.setItem("userID", data.user_id);
        window.location.href = "/";
    } catch (err) {
        console.error(err);
        errorMsg.textContent = "Network error or server not reachable.";
    }
});
