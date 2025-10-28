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
    const tags = [
        { id: -1, name: "my" },
        { id: -1, name: "liked" },
        { id: -1, name: "disliked" },
        ...(await getTags()),
    ].map((tag) => ({
        id: tag.id,
        name: capitalizeFirstLetter(tag.name),
    }));
    const tagContainer = document.getElementById(tagContainerID);
    tagContainer.innerHTML = "";

    const form = document.createElement("form");
    form.id = "tag-form";
    form.className = "tag-form";
    tagContainer.appendChild(form);

    const makeOption = (value, labelText, checked = false) => {
        const label = document.createElement("label");
        label.className = "tag-option";
        const input = document.createElement("input");
        input.type = "radio";
        input.name = "tag";
        input.value = value;
        input.className = "tag-input";
        if (checked) input.checked = true;
        label.appendChild(input);

        const textSpan = document.createElement("span");
        textSpan.className = "tag-label-text";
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
        const emptyContainer = document.createElement("div");
        emptyContainer.className = "empty-posts-container";

        const message = document.createElement("p");
        message.className = "empty-posts-message";
        message.textContent =
            "There are no posts in this category yet. Be the first to create one!";

        const catImage = document.createElement("img");
        catImage.src = "https://http.cat/404.jpg";
        catImage.alt = "404 Cat";
        catImage.className = "empty-posts-image";

        emptyContainer.appendChild(message);
        emptyContainer.appendChild(catImage);
        container.appendChild(emptyContainer);
        return;
    }

    if (!posts || posts.length === 0) {
        console.log("No posts to display.");
        const emptyContainer = document.createElement("div");
        emptyContainer.className = "empty-posts-container";

        const message = document.createElement("p");
        message.className = "empty-posts-message";
        message.textContent =
            "There are no posts in this category yet. Be the first to create one!";

        const catImage = document.createElement("img");
        catImage.src = "https://http.cat/404.jpg";
        catImage.alt = "404 Cat";
        catImage.className = "empty-posts-image";

        emptyContainer.appendChild(message);
        emptyContainer.appendChild(catImage);
        container.appendChild(emptyContainer);
        return;
    }

    posts.forEach((post) => {
        const postDiv = document.createElement("div");
        postDiv.className = "post-card";

        const title = document.createElement("h2");
        title.className = "post-title";
        title.textContent = post.title;

        const authorDiv = document.createElement("div");
        authorDiv.className = "post-author";
        authorDiv.textContent = `Posted by ${
            post.posted_by || "Anonymous"
        } at ${new Date(post.posted_at).toLocaleString()}`;

        const body = document.createElement("p");
        body.className = "post-body";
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
        actionsDiv.className = "post-actions";
        postDiv.appendChild(actionsDiv);

        const showComments = document.createElement("button");
        showComments.type = "button";
        showComments.className = "btn btn-comments";
        showComments.textContent = `Show Comments (${
            (post.comments || []).length
        })`;
        if (post.comments.length === 0) {
            showComments.textContent = "No comments yet";
            showComments.disabled = true;
        }
        showComments.setAttribute("aria-expanded", "false");
        let commentsVisible = false;
        const commentsContainer = document.createElement("div");
        commentsContainer.className = "comments-container hidden";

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
    const quickInput = document.getElementById("quick-title-input");
    const expandedSection = document.querySelector(".create-expanded");

    const loggedIn = localStorage.getItem("username") != null;
    if (quickInput) {
        quickInput.disabled = !loggedIn;
        quickInput.title = loggedIn ? "" : "Log in to create post";
        quickInput.placeholder = loggedIn
            ? "Create new post"
            : "Log in to create post";
    }

    if (quickInput && expandedSection) {
        quickInput.addEventListener("focus", () => {
            expandedSection.classList.remove("hidden");
            quickInput.placeholder = "Post title";
        });

        expandedSection.addEventListener("focusout", (e) => {
            if (expandedSection.contains(e.relatedTarget)) return;
            const body = form.querySelector('textarea[name="body"]');
            const titleVal = quickInput.value.trim();
            const bodyVal = body ? body.value.trim() : "";
            if (!titleVal && !bodyVal) {
                expandedSection.classList.add("hidden");
                quickInput.placeholder = "Create new post";
            }
        });
    }

    if (cancel) {
        cancel.onclick = (e) => {
            e.preventDefault();
            if (expandedSection) expandedSection.classList.add("hidden");
            if (form) form.reset();
            if (quickInput) {
                quickInput.placeholder = "Create new post";
                quickInput.value = "";
            }
        };
    }

    // Add tag selector section
    const tagSelector = document.createElement("div");
    tagSelector.className = "tag-selector-container";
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
                '<label class="tag-selector-label">Select categories:</label><div class="tag-selector"></div>';
            const container = tagSelector.querySelector(".tag-selector");

            tags.forEach((tag) => {
                const tagBtn = document.createElement("label");
                tagBtn.className = "tag-option";
                const input = document.createElement("input");
                input.type = "checkbox";
                input.name = "post-tags";
                input.value = tag.name;
                input.className = "tag-input";
                const textSpan = document.createElement("span");
                textSpan.className = "tag-label-text";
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
        warningDiv.className = "create-post-warning hidden";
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
                if (quickInput) {
                    quickInput.placeholder = "Create new post";
                    quickInput.value = "";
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
    button.className = "leave-comment-btn btn btn-action";
    button.textContent = "Leave a Comment";

    const loggedIn = isLoggedIn();
    if (!loggedIn) {
        button.disabled = true;
        button.title = "Log in to comment";
        return button;
    }

    const commentForm = document.createElement("form");
    commentForm.className = "comment-form";
    commentForm.name = "leave-comment-form";
    commentForm.innerHTML = `
        <textarea placeholder="Your comment" required class="form-textarea"></textarea>
        <button type="submit" class="btn btn-success">Submit</button>
        <button type="button" class="btn btn-cancel cancel-comment-btn">Cancel</button>
    `;
    const commentInput = commentForm.querySelector("textarea");
    const submitButton = commentForm.querySelector("button[type='submit']");
    const cancelButton = commentForm.querySelector(".cancel-comment-btn");

    cancelButton.onclick = (e) => {
        e.preventDefault();
        commentForm.remove();
        button.style.display = "inline";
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

            button.style.display = "inline";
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
    result.className = "reaction-controls";
    const loggedInUser = isLoggedIn();

    const like = document.createElement(loggedInUser ? "button" : "div");
    if (like.tagName === "BUTTON") like.type = "button";
    like.textContent = "👍 ";
    like.className = loggedInUser ? "reaction-btn" : "reaction-inactive";
    const likeSpan = document.createElement("span");
    likeSpan.className = "reaction-count";
    likeSpan.textContent = String(reactions.likes || 0);
    like.appendChild(likeSpan);

    const dislike = document.createElement(loggedInUser ? "button" : "div");
    if (dislike.tagName === "BUTTON") dislike.type = "button";
    dislike.textContent = "👎 ";
    dislike.className = loggedInUser ? "reaction-btn" : "reaction-inactive";
    const dislikeSpan = document.createElement("span");
    dislikeSpan.className = "reaction-count";
    dislikeSpan.textContent = String(reactions.dislikes || 0);
    dislike.appendChild(dislikeSpan);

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
            like.disabled = true;
            dislike.disabled = true;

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
            console.log("Updated reactions:", reactions);
        } catch (err) {
            showWarning("Failed to update reaction: " + (err.message || err));
        } finally {
            like.disabled = false;
            dislike.disabled = false;
        }
    };

    dislike.onclick = async () => {
        try {
            like.disabled = true;
            dislike.disabled = true;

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
    });

    document.querySelectorAll(".reaction-inactive").forEach((el) => {
        el.title = loggedIn ? "" : "Log in to react";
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
        loginLink.className = "auth-link auth-login";
        const signupLink = document.createElement("a");
        signupLink.href = "/register";
        signupLink.textContent = "Sign Up";
        signupLink.className = "auth-link auth-signup btn btn-primary";
        container.append(loginLink, document.createTextNode(" "), signupLink);
    } else {
        const usernameSpan = document.createElement("span");
        usernameSpan.textContent = `Hello, ${username}`;
        usernameSpan.className = "auth-username";
        const logoutButton = document.createElement("button");
        logoutButton.type = "button";
        logoutButton.textContent = "Logout";
        logoutButton.className = "btn btn-secondary auth-logout";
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
        container.innerHTML = `<div class="error-message">Error: ${error.message}</div>`;
    }
}

function isLoggedIn() {
    return Boolean(localStorage.getItem("username"));
}

function showWarning(msg, type = "general") {
    if (type === "post") {
        const warningDiv = document.querySelector(".create-post-warning");
        if (warningDiv) {
            warningDiv.textContent = msg;
            warningDiv.classList.remove("hidden");
            setTimeout(() => warningDiv.classList.add("hidden"), 5000);
            return;
        }
    }
    if (type === "comment") {
        const activeCommentForm = document.querySelector(
            ".comment-form.showing-warning"
        );
        if (activeCommentForm) {
            let warningDiv =
                activeCommentForm.querySelector(".comment-warning");
            if (!warningDiv) {
                warningDiv = document.createElement("div");
                warningDiv.className = "comment-warning";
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
    container.className = "post-tags";
    (tags || []).forEach((tag) => {
        const tagName = typeof tag === "string" ? tag : tag?.name || "";
        const tagEl = document.createElement("span");
        tagEl.className = "tag-label";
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
    result.className = "comment-item";
    nameContainer.className = "comment-user";
    bodyContainer.className = "comment-body";
    nameContainer.textContent = user || "Anonymous";
    bodyContainer.textContent = body || "";
    result.appendChild(nameContainer);
    result.appendChild(bodyContainer);
    result.appendChild(reactionsDiv);
    return result;
}
