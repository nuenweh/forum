import {
    createComment,
    createPost,
    dislikePost,
    getAllPosts,
    getPostComments,
    getPostReactions,
    getPostTags,
    getSession,
    getTags,
    likePost,
    unreact,
} from "./api.js";

const postContainerID = "post-container";
const tagContainerID = "category-select";

async function logout() {
    const options = {
        method: "DELETE",
    };

    const response = await fetch(`/login`, options);
    if (!response.ok) throw new Error(`logout failed: ${response.status}`);
    localStorage.removeItem("username");
    localStorage.removeItem("email");
    localStorage.removeItem("userID");
    window.location.href = "/";
}

async function renderTags() {
    const tags = await getTags();
    const tagContainer = document.getElementById(tagContainerID);
    tagContainer.innerHTML = "";

    const form = document.createElement("form");
    form.id = "tag-form";
    tagContainer.appendChild(form);

    // helper to create a radio + label wrapped for better accessibility
    const makeOption = (value, labelText, checked = false) => {
        const label = document.createElement("label");
        const input = document.createElement("input");
        input.type = "radio";
        input.name = "tag";
        input.value = value;
        if (checked) input.checked = true;
        label.appendChild(input);
        label.appendChild(document.createTextNode(" " + labelText));
        return label;
    };

    form.appendChild(makeOption("", "All", true));

    tags.forEach((tag) => {
        const safeName = String(tag.name || "").trim();
        form.appendChild(makeOption(safeName, safeName));
    });

    form.onchange = (e) => {
        e.preventDefault();
        const fd = new FormData(form);
        const selected = fd.get("tag") || "";
        renderAndHandle(() => renderPosts(selected), postContainerID);
    };
}

async function renderPosts(tag = "") {
    const container = document.getElementById(postContainerID);
    container.innerHTML = "";

    const posts = await getPostsJson(tag);

    posts.forEach((post) => {
        const postDiv = document.createElement("div");
        postDiv.className = "post";

        const title = document.createElement("h3");
        title.textContent = post.title;
        const body = document.createElement("p");
        body.textContent = post.body;

        postDiv.append(title, body);

        const reactionsDiv = reactionDiv(
            post.reactions || { likes: 0, dislikes: 0, user_disliked: null },
            post.id
        );
        postDiv.appendChild(reactionsDiv);

        const tagsElement = tagsDiv(post.tags || []);

        const showComments = document.createElement("button");
        showComments.type = "button";
        showComments.textContent = `Show Comments (${
            (post.comments || []).length
        })`;
        showComments.setAttribute("aria-expanded", "false");
        let commentsVisible = false;
        const commentsContainer = document.createElement("div");
        commentsContainer.style.display = "none";

        // Always render leave-comment button; leaveCommentBtn itself will disable when needed
        const leaveComment = leaveCommentBtn(
            post.id,
            commentsContainer,
            showComments
        );
        postDiv.appendChild(leaveComment);

        showComments.onclick = () => {
            commentsVisible = !commentsVisible;
            commentsContainer.style.display = commentsVisible
                ? "block"
                : "none";
            // compute count from actual DOM so newly appended comments are reflected
            const count = commentsContainer.children.length;
            showComments.textContent = `${
                commentsVisible ? "Hide" : "Show"
            } Comments (${count})`;
            showComments.setAttribute("aria-expanded", String(commentsVisible));
        };

        postDiv.appendChild(tagsElement);
        postDiv.appendChild(showComments);
        postDiv.appendChild(commentsContainer);

        // Render comments
        (post.comments || []).forEach((comment) => {
            const commentElement = commentDiv(comment.posted_by, comment.body);
            commentsContainer.appendChild(commentElement);
        });
        container.appendChild(postDiv);
    });
}

// helper to read currently selected tag (used to re-render after creating a post)
function getSelectedTag() {
    const form = document.getElementById("tag-form");
    if (!form) return "";
    const fd = new FormData(form);
    return fd.get("tag") || "";
}

// Setup the inline create-post UI: toggle button, cancel, and submit handling.
function setupCreatePostUI() {
    const btn = document.getElementById("show-create-post");
    const container = document.getElementById("create-post-container");
    if (!btn || !container) return;

    const form = document.getElementById("create-post-form");
    const cancel = document.getElementById("create-post-cancel");

    // set initial enabled/disabled state based on login
    const setCreateBtnState = () => {
        const loggedIn = localStorage.getItem("username") != null;
        btn.disabled = !loggedIn;
        btn.title = loggedIn ? "" : "Log in to create post";
    };
    setCreateBtnState();

    btn.onclick = () => {
        // if disabled, do nothing
        if (btn.disabled) return;
        const isHidden = getComputedStyle(container).display === "none";
        container.style.display = isHidden ? "" : "none";
        btn.textContent = isHidden ? "Hide New Post" : "New Post";
    };

    if (cancel) {
        cancel.onclick = (e) => {
            e.preventDefault();
            container.style.display = "none";
            btn.textContent = "New Post";
            if (form) form.reset();
        };
    }

    if (form) {
        form.onsubmit = async (e) => {
            e.preventDefault();
            const title = m.querySelector('input[name="title"]').value.trim();
            const body = form
                .querySelector('textarea[name="body"]')
                .value.trim();
            if (!title || !body) {
                showWarning("Title and body are required.");
                return;
            }
            try {
                await createPost(title, body);
                form.reset();
                container.style.display = "none";
                btn.textContent = "New Post";
                // Re-render posts preserving the selected tag
                const tag = getSelectedTag();
                renderAndHandle(() => renderPosts(tag), postContainerID);
            } catch (err) {
                showWarning("Failed to create post: " + (err.message || err));
            }
        };
    }
}

function leaveCommentBtn(postID, commentsContainer, showCommentsBtn) {
    // Create the button for leaving a comment (always render it, but may be disabled)
    const button = document.createElement("button");
    button.type = "button";
    button.className = "leave-comment-btn";
    button.textContent = "Leave a Comment";

    const loggedIn = isLoggedIn();
    if (!loggedIn) {
        // disabled, with hover hint
        button.disabled = true;
        button.title = "Log in to comment";
        // do not attach any onclick so clicking does nothing
        return button;
    }

    // logged in: normal behavior
    const commentForm = document.createElement("form");
    commentForm.innerHTML = `
        <textarea placeholder="Your comment" required></textarea>
        <button type="submit">Submit</button>
    `;
    commentForm.onsubmit = async (e) => {
        e.preventDefault();
        const commentInput = commentForm.querySelector("textarea");
        // use value (not textContent)
        const comment = commentInput.value.trim();
        if (!comment) return;
        try {
            await createComment(postID, comment, postID);
            commentInput.value = "";
            button.style.display = "inline";
            commentsContainer.appendChild(
                commentDiv(localStorage.getItem("username"), comment)
            );
            commentForm.remove();

            // update the showComments button to reflect the new count
            const count = commentsContainer.children.length;
            const isVisible = commentsContainer.style.display !== "none";
            showCommentsBtn.textContent = `${
                isVisible ? "Hide" : "Show"
            } Comments (${count})`;
            showCommentsBtn.setAttribute("aria-expanded", String(isVisible));

            if (!isVisible) {
                // open comments if they were hidden (existing behavior)
                showCommentsBtn.click();
            }
        } catch (err) {
            showWarning("Failed to submit comment: " + (err.message || err));
        }
    };
    button.onclick = () => {
        button.style.display = "none";
        button.parentNode.insertBefore(commentForm, button.nextSibling);
    };
    return button;
}

function reactionDiv(reactions, postID) {
    const result = document.createElement("div");
    const loggedInUser = isLoggedIn();

    const like = document.createElement(loggedInUser ? "button" : "div");
    if (like.tagName === "BUTTON") like.type = "button";
    like.textContent = "👍 ";
    // mark for potential runtime updates
    like.className = loggedInUser ? "reaction-btn" : "reaction-inactive";
    const likeSpan = document.createElement("span");
    likeSpan.textContent = String(reactions.likes || 0);
    like.appendChild(likeSpan);

    const dislike = document.createElement(loggedInUser ? "button" : "div");
    if (dislike.tagName === "BUTTON") dislike.type = "button";
    dislike.textContent = "👎 ";
    dislike.className = loggedInUser ? "reaction-btn" : "reaction-inactive";
    const dislikeSpan = document.createElement("span");
    dislikeSpan.textContent = String(reactions.dislikes || 0);
    dislike.appendChild(dislikeSpan);

    if (!loggedInUser) {
        // non-interactive but add hint on hover; keep visual (not greyed)
        like.title = "Log in to react";
        dislike.title = "Log in to react";
        result.append(like, dislike);
        return result;
    }

    let reactionState = null; // null, "like", "dislike"
    if (reactions.user_disliked != null) {
        reactionState = reactions.user_disliked ? "dislike" : "like";
    }

    // initialize active class based on current state
    if (reactionState === "like") {
        like.classList.add("active-reaction");
        dislike.classList.remove("active-reaction");
    } else if (reactionState === "dislike") {
        dislike.classList.add("active-reaction");
        like.classList.remove("active-reaction");
    } else {
        like.classList.remove("active-reaction");
        dislike.classList.remove("active-reaction");
    }

    like.onclick = async () => {
        try {
            if (reactionState === "like") {
                await unreact(postID);
                reactions.likes = Math.max(0, (reactions.likes || 0) - 1);
                likeSpan.textContent = String(reactions.likes);
                reactionState = null;
                like.classList.remove("active-reaction");
            } else {
                await likePost(postID);
                if (reactionState === "dislike") {
                    reactions.dislikes = Math.max(
                        0,
                        (reactions.dislikes || 0) - 1
                    );
                    dislikeSpan.textContent = String(reactions.dislikes);
                    dislike.classList.remove("active-reaction");
                }
                reactions.likes = (reactions.likes || 0) + 1;
                likeSpan.textContent = String(reactions.likes);
                reactionState = "like";
                like.classList.add("active-reaction");
            }
        } catch (err) {
            showWarning("Failed to update reaction: " + (err.message || err));
        }
    };

    dislike.onclick = async () => {
        try {
            if (reactionState === "dislike") {
                await unreact(postID);
                reactions.dislikes = Math.max(0, (reactions.dislikes || 0) - 1);
                dislikeSpan.textContent = String(reactions.dislikes);
                reactionState = null;
                dislike.classList.remove("active-reaction");
            } else {
                await dislikePost(postID);
                if (reactionState === "like") {
                    reactions.likes = Math.max(0, (reactions.likes || 0) - 1);
                    likeSpan.textContent = String(reactions.likes);
                    like.classList.remove("active-reaction");
                }
                reactions.dislikes = (reactions.dislikes || 0) + 1;
                dislikeSpan.textContent = String(reactions.dislikes);
                reactionState = "dislike";
                dislike.classList.add("active-reaction");
            }
        } catch (err) {
            showWarning("Failed to update reaction: " + (err.message || err));
        }
    };

    result.append(like, dislike);
    return result;
}

// small helper to update UI elements that depend on auth state without a full reload
function updateAuthUI() {
    const loggedIn = localStorage.getItem("username") != null;

    // create post button
    const createBtn = document.getElementById("show-create-post");
    if (createBtn) {
        createBtn.disabled = !loggedIn;
        createBtn.title = loggedIn ? "" : "Log in to create post";
    }

    // leave-comment buttons that are already rendered
    document.querySelectorAll(".leave-comment-btn").forEach((btn) => {
        btn.disabled = !loggedIn;
        btn.title = loggedIn ? "" : "Log in to comment";
    });

    // reaction inactive elements: update title/hint if still present
    document.querySelectorAll(".reaction-inactive").forEach((el) => {
        el.title = loggedIn ? "" : "Log in to react";
    });
}

async function getPostsJson(tag = "") {
    const posts = await getAllPosts(tag);
    await Promise.all(
        posts.map(async (post) => {
            post.comments = await getPostComments(post.id);
            post.reactions = await getPostReactions(post.id);
            post.tags = await getPostTags(post.id);
        })
    );
    return posts;
}

function setupAuthButton() {
    const container = document.getElementById("auth-container");
    container.innerHTML = "";
    const username = localStorage.getItem("username");
    if (username == null) {
        const loginLink = document.createElement("a");
        loginLink.href = "/login";
        loginLink.textContent = "Login";
        const signupLink = document.createElement("a");
        signupLink.href = "/register";
        signupLink.textContent = "Sign Up";
        container.append(loginLink, document.createTextNode(" "), signupLink);
    } else {
        const usernameSpan = document.createElement("span");
        usernameSpan.textContent = `Hello, ${username}`;
        const logoutButton = document.createElement("button");
        logoutButton.type = "button";
        logoutButton.textContent = "Logout";
        logoutButton.onclick = () => {
            localStorage.removeItem("username");
            logout().then(() => {
                location.reload();
            });
        };
        container.append(
            usernameSpan,
            document.createTextNode(" "),
            logoutButton
        );
    }
}

async function renderAndHandle(renderer, eltID) {
    try {
        await renderer();
    } catch (error) {
        const container = document.getElementById(eltID);
        container.innerHTML = `<div class="error">Error: ${error.message}</div>`;
    }
}

// helper: centralized login check
function isLoggedIn() {
    // return a true/false indicating whether we have a cached username
    return Boolean(localStorage.getItem("username"));
}

function showWarning(msg) {
    const container = document.getElementById("warning-container");
    if (container) {
        container.textContent = msg;
        container.style.display = "block";
    }
}

// initialize UI pieces
(async function initUI() {
    // If we think the user is logged in, verify the server session.
    if (isLoggedIn()) {
        console.log("Verifying session with server...");
        try {
            const session = await getSession();
            if (session != null) {
                console.log("Session is valid:", session);
                localStorage.setItem("username", session.name);
                localStorage.setItem("email", session.email);
                localStorage.setItem("userID", session.user_id);
            } else {
                // Server says session is gone: clear local state and update UI.
                console.log("Session is invalid.");
                localStorage.removeItem("username");
                localStorage.removeItem("email");
                localStorage.removeItem("userID");
                showWarning("Session expired — please log in.");
            }
        } catch (err) {
            // Network/server error while checking session — don't force navigation.
            console.warn("Failed to check session:", err);
        }
    } else {
        // Not logged in: ensure local state is cleared. Do NOT redirect to "/".
        localStorage.removeItem("username");
        localStorage.removeItem("email");
        localStorage.removeItem("userID");
    }

    setupAuthButton();
    setupCreatePostUI();
    updateAuthUI();
    // update UI on cross-tab auth changes
    window.addEventListener("storage", () => updateAuthUI());

    // Poll the server periodically to detect server-side session expiry.
    // If the session is invalidated on the server, clear local state and update UI.
    setInterval(async () => {
        if (!isLoggedIn()) return;
        try {
            const session = await getSession();
            if (session == null) {
                localStorage.removeItem("username");
                localStorage.removeItem("email");
                localStorage.removeItem("userID");
                setupAuthButton();
                updateAuthUI();
                showWarning("Session expired — please log in.");
            }
        } catch (err) {
            console.warn("Session poll failed:", err);
        }
    }, 30000); // poll every 30s (adjust as desired)

    renderAndHandle(renderTags, tagContainerID);
    renderAndHandle(renderPosts, postContainerID);
})();

function tagsDiv(tags) {
    const container = document.createElement("div");
    // tags may be an array of { name: "foo" } or just strings
    (tags || []).forEach((tag) => {
        const tagName = typeof tag === "string" ? tag : tag?.name || "";
        const tagEl = document.createElement("span");
        tagEl.className = "tag";
        tagEl.textContent = tagName;
        container.appendChild(tagEl);
    });
    return container;
}

function commentDiv(user, body) {
    const nameContainer = document.createElement("div");
    const bodyContainer = document.createElement("div");
    const result = document.createElement("div");
    nameContainer.className = "comment-user";
    bodyContainer.className = "comment-body";
    nameContainer.textContent = user || "Anonymous";
    bodyContainer.textContent = body || "";
    result.appendChild(nameContainer);
    result.appendChild(bodyContainer);
    return result;
}
