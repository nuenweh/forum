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
const maxPostTitleLength = 128;
const maxPostBodyLength = 2048;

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

function capitalizeFirstLetter(val) {
    return String(val).charAt(0).toUpperCase() + String(val).slice(1);
}

async function renderTags() {
    let tags = await getTags();
    if (isLoggedIn()) {
        tags = [
            { id: -1, name: "my" },
            { id: -1, name: "liked" },
            { id: -1, name: "disliked" },
            ...tags,
        ];
    }
    tags = tags.map((tag) => ({
        id: tag.id,
        name: capitalizeFirstLetter(tag.name),
    }));
    const tagContainer = document.getElementById(tagContainerID);
    tagContainer.innerHTML = "";

    const form = document.createElement("form");
    form.id = "tag-form";
    form.className = "flex flex-wrap gap-2";
    tagContainer.appendChild(form);

    const makeOption = (value, labelText, checked = false) => {
        const label = document.createElement("label");
        label.className =
            "inline-flex items-center space-x-1 bg-gray-200 rounded px-2 py-1 cursor-pointer hover:bg-gray-300";
        const input = document.createElement("input");
        input.type = "radio";
        input.name = "tag";
        input.value = value;
        input.className = "form-radio text-blue-600";
        if (checked) input.checked = true;
        label.appendChild(input);

        const textSpan = document.createElement("span");
        textSpan.className = "text-sm font-medium";
        textSpan.textContent = labelText;
        label.appendChild(textSpan);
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

    let posts;
    try {
        posts = await getPostsJson(tag);
    } catch (err) {
        console.error("Failed to fetch posts:", err);
        if (err.status != 404) {
            showWarning(`Failed to load posts: ${err.message || err}`, "post");
            return;
        }
        const emptyContainer = document.createElement("div");
        emptyContainer.className =
            "flex flex-col items-center justify-center py-8 text-center";

        const message = document.createElement("p");
        message.className = "text-lg text-gray-600 mb-4 break-words";
        message.textContent =
            "There are no posts in this category yet. Be the first to create one!";

        const catImage = document.createElement("img");
        catImage.src = "https://http.cat/404.jpg";
        catImage.alt = "404 Cat";
        catImage.className = "w-64 max-w-full rounded shadow";

        emptyContainer.appendChild(message);
        emptyContainer.appendChild(catImage);
        container.appendChild(emptyContainer);
        return;
    }

    if (!posts || posts.length === 0) {
        console.log("No posts to display.");
        const emptyContainer = document.createElement("div");
        emptyContainer.className =
            "flex flex-col items-center justify-center py-8 text-center";

        const message = document.createElement("p");
        message.className = "text-lg text-gray-600 mb-4 break-words";
        message.textContent =
            "There are no posts in this category yet. Be the first to create one!";

        const catImage = document.createElement("img");
        catImage.src = "https://http.cat/404.jpg";
        catImage.alt = "404 Cat";
        catImage.className = "w-64 max-w-full rounded shadow";

        emptyContainer.appendChild(message);
        emptyContainer.appendChild(catImage);
        container.appendChild(emptyContainer);
        return;
    }

    posts.forEach((post) => {
        const postDiv = document.createElement("div");
        postDiv.className = "bg-white shadow rounded-lg p-4 space-y-2";

        const title = document.createElement("h2");
        title.className = "text-xl font-semibold text-gray-800 break-words";
        title.textContent = post.title;

        const authorDiv = document.createElement("div");
        authorDiv.className = "text-sm text-gray-500 break-words";
        authorDiv.textContent = `Posted by ${
            post.posted_by || "Anonymous"
        } at ${new Date(post.posted_at).toLocaleString()}`;

        const body = document.createElement("p");
        body.className = "text-gray-700 break-words";
        body.textContent = post.body;

        postDiv.append(title, authorDiv, body);

        const reactionsDiv = reactionDiv(
            post.reactions || { likes: 0, dislikes: 0, user_disliked: null },
            post.id
        );
        postDiv.appendChild(reactionsDiv);

        const tagsElement = tagsDiv(post.tags || []);
        postDiv.appendChild(tagsElement);

        const actionsDiv = document.createElement("div");
        actionsDiv.className = "flex space-x-2 mt-4";
        postDiv.appendChild(actionsDiv);

        const showComments = document.createElement("button");
        showComments.type = "button";
        showComments.className =
            "bg-blue-500 text-white px-3 py-1 rounded hover:bg-blue-600";
        showComments.textContent = `Show Comments (${
            (post.comments || []).length
        })`;
        if (post.comments.length === 0) {
            showComments.textContent = "No comments yet";
            showComments.disabled = true;
            showComments.className += " opacity-50 cursor-not-allowed";
        }
        showComments.setAttribute("aria-expanded", "false");
        let commentsVisible = false;
        const commentsContainer = document.createElement("div");
        commentsContainer.className = "mt-4 space-y-2 hidden";

        const leaveComment = leaveCommentBtn(
            post.id,
            commentsContainer,
            showComments
        );
        actionsDiv.appendChild(leaveComment);
        actionsDiv.appendChild(showComments);

        showComments.onclick = () => {
            commentsVisible = !commentsVisible;
            if (commentsVisible) {
                commentsContainer.classList.remove("hidden");
            } else {
                commentsContainer.classList.add("hidden");
            }

            const count = commentsContainer.children.length;
            showComments.textContent = `${
                commentsVisible ? "Hide" : "Show"
            } Comments (${count})`;
            showComments.setAttribute("aria-expanded", String(commentsVisible));
        };

        postDiv.appendChild(commentsContainer);

        (post.comments || []).forEach((comment) => {
            const commentElement = commentDiv(
                comment.posted_by,
                comment.body,
                comment.id,
                comment.reactions
            );
            commentsContainer.appendChild(commentElement);
        });
        container.appendChild(postDiv);
    });
}

function getSelectedTag() {
    const form = document.getElementById("tag-form");
    if (!form) return "";
    const fd = new FormData(form);
    return fd.get("tag") || "";
}

function setupCreatePostUI() {
    const container = document.getElementById("create-post-container");
    if (!container) return;

    const form = document.getElementById("create-post-form");
    const cancel = document.getElementById("create-post-cancel");
    const titleInput = document.getElementById("quick-title-input");
    const expandedSection = document.querySelector(".create-expanded");

    const loggedIn = localStorage.getItem("username") != null;
    if (titleInput) {
        titleInput.disabled = !loggedIn;
        titleInput.title = loggedIn ? "" : "Log in to create post";
        titleInput.placeholder = loggedIn
            ? "Create new post"
            : "Log in to create post";
    }

    if (titleInput && expandedSection) {
        titleInput.addEventListener("focus", () => {
            expandedSection.classList.remove("hidden");
            titleInput.placeholder = "Post title";
        });

        form.addEventListener("focusout", (e) => {
            const body = form.querySelector('textarea[name="body"]');
            const titleVal = titleInput.value.trim();
            const bodyVal = body ? body.value.trim() : "";
            if (!titleVal && !bodyVal) {
                expandedSection.classList.add("hidden");
                titleInput.placeholder = "Create new post";
            }
        });
    }

    if (cancel) {
        cancel.onclick = (e) => {
            e.preventDefault();
            if (expandedSection) expandedSection.classList.add("hidden");
            if (form) form.reset();
            if (titleInput) {
                titleInput.placeholder = "Create new post";
                titleInput.value = "";
            }
        };
    }

    // Add tag selector section
    const tagSelector = document.createElement("div");
    tagSelector.className = "space-y-2";
    if (expandedSection) {
        expandedSection.insertBefore(
            tagSelector,
            form.querySelector('button[type="submit"]').parentNode
        );
    }

    // Load and render available tags
    const loadTags = async () => {
        try {
            const tags = (await getTags()).map((tag) => ({
                id: tag.id,
                name: capitalizeFirstLetter(tag.name),
            }));
            tagSelector.innerHTML =
                '<label class="block text-sm font-medium text-gray-700">Select categories:</label><div class="flex flex-wrap gap-2"></div>';
            const container = tagSelector.querySelector(".flex");

            tags.forEach((tag) => {
                const tagBtn = document.createElement("label");
                tagBtn.className =
                    "inline-flex items-center space-x-1 bg-blue-100 rounded px-2 py-1 cursor-pointer hover:bg-blue-200";
                const input = document.createElement("input");
                input.type = "checkbox";
                input.name = "post-tags";
                input.value = tag.name;
                input.className = "form-checkbox text-blue-600";
                const textSpan = document.createElement("span");
                textSpan.className = "text-sm font-medium";
                textSpan.textContent = tag.name;
                tagBtn.append(input, textSpan);
                container.appendChild(tagBtn);
            });
        } catch (err) {
            console.error("Failed to load tags:", err);
        }
    };
    loadTags();

    if (form) {
        // Add warning div to form
        const warningDiv = document.createElement("div");
        warningDiv.className =
            "bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded hidden";
        form.insertBefore(warningDiv, form.firstChild);

        form.onsubmit = async (e) => {
            e.preventDefault();
            const title = form
                .querySelector('input[name="title"]')
                .value.trim();
            const body = form
                .querySelector('textarea[name="body"]')
                .value.trim();
            if (!title || !body) {
                showWarning("Title and body are required.", "post");
                return;
            }

            if (title.length > maxPostTitleLength) {
                showWarning(
                    `Title exceeds maximum length of ${maxPostTitleLength} characters.`,
                    "post"
                );
                return;
            }

            if (body.length > maxPostBodyLength) {
                showWarning(
                    `Body exceeds maximum length of ${maxPostBodyLength} characters.`,
                    "post"
                );
                return;
            }

            // Get selected tags
            const selectedTags = Array.from(
                form.querySelectorAll('input[name="post-tags"]:checked')
            ).map((input) => input.value);

            if (selectedTags.length === 0) {
                showWarning(
                    "Please select at least one category for your post.",
                    "post"
                );
                return;
            }

            try {
                await createPost(title, body, selectedTags);
                console.log("Post created successfully");
                form.reset();
                if (expandedSection) expandedSection.classList.add("hidden");
                if (titleInput) {
                    titleInput.placeholder = "Create new post";
                    titleInput.value = "";
                }

                const tag = getSelectedTag();
                renderAndHandle(() => renderPosts(tag), postContainerID);
            } catch (err) {
                console.log("Failed to create post:", err);
                showWarning(
                    "Failed to create post: " + (err.message || err),
                    "post"
                );
            }
        };
    }
}

function leaveCommentBtn(postID, commentsContainer, showCommentsBtn) {
    const button = document.createElement("button");
    button.type = "button";
    button.className =
        "bg-green-500 text-white px-3 py-1 rounded hover:bg-green-600";
    button.textContent = "Leave a Comment";

    const loggedIn = isLoggedIn();
    if (!loggedIn) {
        button.disabled = true;
        button.title = "Log in to comment";
        button.className += " opacity-50 cursor-not-allowed";
        return button;
    }

    const commentForm = document.createElement("form");
    commentForm.className = "space-y-2";
    commentForm.name = "leave-comment-form";
    commentForm.innerHTML = `
        <textarea placeholder="Your comment" required class="w-full p-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"></textarea>
        <button type="submit" class="bg-green-500 text-white px-4 py-2 rounded hover:bg-green-600">Submit</button>
        <button type="button" class="bg-gray-500 text-white px-4 py-2 rounded hover:bg-gray-600 cancel-comment-btn">Cancel</button>
    `;
    const commentInput = commentForm.querySelector("textarea");
    const submitButton = commentForm.querySelector("button[type='submit']");
    const cancelButton = commentForm.querySelector(".cancel-comment-btn");

    cancelButton.onclick = (e) => {
        e.preventDefault();
        commentForm.remove();
        button.style.display = "inline-block";
    };

    commentForm.onsubmit = async (e) => {
        e.preventDefault();
        commentForm.classList.add("showing-warning");
        const comment = commentInput.value.trim();
        if (!comment) return;
        if (comment.length > maxPostBodyLength) {
            showWarning(
                `Comment exceeds maximum length of ${maxPostBodyLength} characters.`,
                "comment"
            );
            return;
        }
        try {
            submitButton.disabled = true;
            const commentObj = await createComment(postID, comment, postID);
            console.log("Created comment:", commentObj);
            submitButton.disabled = false;
            commentInput.value = "";

            button.style.display = "inline-block";
            commentsContainer.appendChild(
                commentDiv(
                    localStorage.getItem("username"),
                    comment,
                    null,
                    commentObj.id
                )
            );
            commentForm.remove();

            const count = commentsContainer.children.length;
            const isVisible = !commentsContainer.classList.contains("hidden");
            showCommentsBtn.textContent = `${
                isVisible ? "Hide" : "Show"
            } Comments (${count})`;
            showCommentsBtn.setAttribute("aria-expanded", String(isVisible));

            showCommentsBtn.disabled = false;
            if (!isVisible) {
                showCommentsBtn.click();
            }
        } catch (err) {
            submitButton.disabled = false;
            showWarning(
                "Failed to submit comment: " + (err.message || err),
                "comment"
            );
        }
        commentForm.classList.remove("showing-warning");
    };
    button.onclick = () => {
        button.style.display = "none";
        button.parentNode.insertBefore(commentForm, button.nextSibling);
    };
    return button;
}

function reactionDiv(reactions, postID) {
    const result = document.createElement("div");
    result.className = "flex space-x-4 mt-2";
    const loggedInUser = isLoggedIn();

    const likeActive =
        "font-bold bg-blue-100 ring-2 ring-blue-500 rounded-full p-1 -m-1";
    const dislikeActive =
        "font-bold bg-red-100 ring-2 ring-red-500 rounded-full p-1 -m-1";

    const likeDefault =
        "text-blue-500 hover:text-blue-700 hover:bg-gray-100 rounded-full p-1 -m-1";
    const dislikeDefault =
        "text-red-500 hover:text-red-700 hover:bg-gray-100 rounded-full p-1 -m-1";

    const createReactionButton = (isLike) => {
        const button = document.createElement(loggedInUser ? "button" : "div");
        if (button.tagName === "BUTTON") button.type = "button";

        const count = isLike ? reactions.likes || 0 : reactions.dislikes || 0;

        button.textContent = isLike ? "👍 " : "👎 ";
        button.className = loggedInUser
            ? `flex items-center transition duration-150 ease-in-out ${
                  isLike ? likeDefault : dislikeDefault
              }`
            : "flex items-center text-gray-400";

        const countSpan = document.createElement("span");
        countSpan.className = "ml-1 font-medium";
        countSpan.textContent = String(count);
        button.appendChild(countSpan);

        return { button, countSpan };
    };

    const { button: like, countSpan: likeSpan } = createReactionButton(true);
    const { button: dislike, countSpan: dislikeSpan } =
        createReactionButton(false);

    if (!loggedInUser) {
        like.title = "Log in to react";
        dislike.title = "Log in to react";
        result.append(like, dislike);
        return result;
    }

    let reactionState = null; // null, "like", "dislike"
    if (reactions.user_disliked != null) {
        reactionState = reactions.user_disliked ? "dislike" : "like";
    }

    /**
     * Updates the visual style of the reaction buttons based on the current state.
     */
    const updateButtonStyles = () => {
        // Reset both buttons to their default state first
        like.classList.remove(...likeActive.split(" "));
        dislike.classList.remove(...dislikeActive.split(" "));
        like.classList.add(...likeDefault.split(" "));
        dislike.classList.add(...dislikeDefault.split(" "));

        if (reactionState === "like") {
            // Apply active styles to like button
            like.classList.add(...likeActive.split(" "));
            like.classList.remove(...likeDefault.split(" "));
        } else if (reactionState === "dislike") {
            // Apply active styles to dislike button
            dislike.classList.add(...dislikeActive.split(" "));
            dislike.classList.remove(...dislikeDefault.split(" "));
        }
    };

    updateButtonStyles();

    like.onclick = async () => {
        try {
            like.disabled = true;
            dislike.disabled = true;

            if (reactionState === "like") {
                await unreact(postID);
                reactions.likes = Math.max(0, (reactions.likes || 0) - 1);
                reactionState = null;
            } else {
                await likePost(postID);
                if (reactionState === "dislike") {
                    reactions.dislikes = Math.max(
                        0,
                        (reactions.dislikes || 0) - 1
                    );
                }
                reactions.likes = (reactions.likes || 0) + 1;
                reactionState = "like";
            }

            updateButtonStyles();
            likeSpan.textContent = String(reactions.likes);
            dislikeSpan.textContent = String(reactions.dislikes);

            console.log("Updated reactions:", reactions);
        } catch (err) {
            showWarning("Failed to update reaction: " + (err.message || err));
        } finally {
            like.disabled = false;
            dislike.disabled = false;
        }
    };

    // --- Dislike Button Logic ---
    dislike.onclick = async () => {
        try {
            like.disabled = true;
            dislike.disabled = true;

            if (reactionState === "dislike") {
                // UNREACT (Dislike -> Neutral)
                await unreact(postID);
                reactions.dislikes = Math.max(0, (reactions.dislikes || 0) - 1);
                reactionState = null;
            } else {
                // DISLIKE (Neutral/Like -> Dislike)
                await dislikePost(postID);
                if (reactionState === "like") {
                    // Previous state was like, decrement like count
                    reactions.likes = Math.max(0, (reactions.likes || 0) - 1);
                }
                reactions.dislikes = (reactions.dislikes || 0) + 1;
                reactionState = "dislike";
            }

            // Update all UI elements once
            updateButtonStyles();
            likeSpan.textContent = String(reactions.likes);
            dislikeSpan.textContent = String(reactions.dislikes);
        } catch (err) {
            showWarning("Failed to update reaction: " + (err.message || err));
        } finally {
            like.disabled = false;
            dislike.disabled = false;
        }
    };

    result.append(like, dislike);
    return result;
}

function updateAuthUI() {
    const loggedIn = localStorage.getItem("username") != null;

    // Update quick create input state
    const quickInput = document.getElementById("quick-title-input");
    if (quickInput) {
        quickInput.disabled = !loggedIn;
        quickInput.title = loggedIn ? "" : "Log in to create post";
    }

    document.querySelectorAll(".leave-comment-btn").forEach((btn) => {
        btn.disabled = !loggedIn;
        btn.title = loggedIn ? "" : "Log in to comment";
        if (!loggedIn) {
            btn.classList.add("opacity-50", "cursor-not-allowed");
        } else {
            btn.classList.remove("opacity-50", "cursor-not-allowed");
        }
    });
}

async function getPostsJson(tag = "") {
    const posts = await getAllPosts(tag);
    await Promise.all(
        posts.map(async (post) => {
            post.comments = await getPostCommentsJson(post.id);
            post.reactions = await getPostReactions(post.id);
            post.tags = (await getPostTags(post.id)).map((tag) => ({
                id: tag.id,
                name: capitalizeFirstLetter(tag.name),
            }));
        })
    );
    return posts;
}

async function getPostCommentsJson(id) {
    const comments = await getPostComments(id);
    await Promise.all(
        comments.map(async (comment) => {
            comment.reactions = await getPostReactions(comment.id);
        })
    );
    return comments;
}

function setupAuthButton() {
    const container = document.getElementById("auth-container");
    container.innerHTML = "";
    const username = localStorage.getItem("username");
    if (username == null) {
        const loginLink = document.createElement("a");
        loginLink.href = "/login";
        loginLink.textContent = "Login";
        loginLink.className = "text-blue-500 hover:underline";
        const signupLink = document.createElement("a");
        signupLink.href = "/register";
        signupLink.textContent = "Sign Up";
        signupLink.className =
            "bg-blue-500 text-white px-4 py-2 rounded hover:bg-blue-600";
        container.append(loginLink, document.createTextNode(" "), signupLink);
    } else {
        const usernameSpan = document.createElement("span");
        usernameSpan.textContent = `Hello, ${username}`;
        usernameSpan.className = "text-gray-700 font-medium";
        const logoutButton = document.createElement("button");
        logoutButton.type = "button";
        logoutButton.textContent = "Logout";
        logoutButton.className =
            "bg-red-500 text-white px-4 py-2 rounded hover:bg-red-600";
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
        container.innerHTML = `<div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded">Error: ${error.message}</div>`;
    }
}

function isLoggedIn() {
    return Boolean(localStorage.getItem("username"));
}

function showWarning(msg, type = "general") {
    if (type === "post") {
        const warningDiv = document.querySelector(".bg-red-100");
        if (warningDiv) {
            warningDiv.textContent = msg;
            warningDiv.classList.remove("hidden");
            setTimeout(() => warningDiv.classList.add("hidden"), 5000);
            return;
        }
    }
    if (type === "comment") {
        const activeCommentForm = document.querySelector(
            ".space-y-2.showing-warning"
        );
        if (activeCommentForm) {
            let warningDiv =
                activeCommentForm.querySelector(".comment-warning");
            if (!warningDiv) {
                warningDiv = document.createElement("div");
                warningDiv.className =
                    "bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded comment-warning";
                activeCommentForm.appendChild(warningDiv);
            }
            warningDiv.textContent = msg;
            warningDiv.classList.remove("hidden");
            setTimeout(() => warningDiv.classList.add("hidden"), 5000);
            return;
        }
    }

    // Fall back to general warning for other cases
    const container = document.getElementById("warning-container");
    const messageSpan = document.getElementById("warning-message");
    if (container && messageSpan) {
        messageSpan.textContent = msg;
        container.classList.remove("hidden");
    }
}

(async function initUI() {
    if (isLoggedIn()) {
        try {
            const session = await getSession();
            if (session != null) {
                localStorage.setItem("username", session.name);
                localStorage.setItem("email", session.email);
                localStorage.setItem("userID", session.user_id);
            } else {
                console.log("Session is invalid.");
                localStorage.removeItem("username");
                localStorage.removeItem("email");
                localStorage.removeItem("userID");
                showWarning("Session expired — please log in.");
            }
        } catch (err) {
            console.warn("Failed to check session:", err);
        }
    } else {
        localStorage.removeItem("username");
        localStorage.removeItem("email");
        localStorage.removeItem("userID");
    }

    setupAuthButton();
    setupCreatePostUI();
    updateAuthUI();
    window.addEventListener("storage", () => updateAuthUI());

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
    }, 30000);

    renderAndHandle(renderTags, tagContainerID);
    renderAndHandle(renderPosts, postContainerID);
})();

function tagsDiv(tags) {
    const container = document.createElement("div");
    container.className = "flex flex-wrap gap-2 mt-2";
    (tags || []).forEach((tag) => {
        const tagName = typeof tag === "string" ? tag : tag?.name || "";
        const tagEl = document.createElement("span");
        tagEl.className = "bg-gray-200 text-gray-700 text-sm px-2 py-1 rounded";
        tagEl.textContent = tagName;
        container.appendChild(tagEl);
    });
    return container;
}

function commentDiv(user, body, id, reactions) {
    const nameContainer = document.createElement("div");
    const bodyContainer = document.createElement("div");
    const result = document.createElement("div");
    const reactionsDiv = reactionDiv(
        reactions || { likes: 0, dislikes: 0, user_disliked: null },
        id
    );
    result.className = "bg-gray-100 p-3 rounded space-y-1";
    nameContainer.className = "text-sm font-medium text-gray-800 break-words";
    bodyContainer.className = "text-gray-700 break-words";
    nameContainer.textContent = user || "Anonymous";
    bodyContainer.textContent = body || "";
    result.appendChild(nameContainer);
    result.appendChild(bodyContainer);
    result.appendChild(reactionsDiv);
    return result;
}
