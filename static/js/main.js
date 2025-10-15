import {
    createComment,
    dislikePost,
    getAllPosts,
    getPostComments,
    getPostReactions,
    getPostTags,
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

        if (localStorage.getItem("username")) {
            const leaveComment = leaveCommentBtn(
                post.id,
                commentsContainer,
                showComments
            );
            postDiv.appendChild(leaveComment);
        }

        showComments.onclick = () => {
            commentsVisible = !commentsVisible;
            commentsContainer.style.display = commentsVisible
                ? "block"
                : "none";
            showComments.textContent = `${
                commentsVisible ? "Hide" : "Show"
            } Comments (${(post.comments || []).length})`;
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

function leaveCommentBtn(postID, commentsContainer, showCommentsBtn) {
    const button = document.createElement("button");
    button.type = "button";
    button.textContent = "Leave a Comment";
    const commentForm = document.createElement("form");
    commentForm.innerHTML = `
        <input type="text" placeholder="Your comment" required>
        <button type="submit">Submit</button>
    `;
    commentForm.onsubmit = async (e) => {
        e.preventDefault();
        const commentInput = commentForm.querySelector("input");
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
            if (commentsContainer.style.display === "none") {
                showCommentsBtn.click();
            }
        } catch (err) {
            alert("Failed to submit comment: " + (err.message || err));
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
    const loggedInUser = localStorage.getItem("username") != null;

    const like = document.createElement(loggedInUser ? "button" : "div");
    if (like.tagName === "BUTTON") like.type = "button";
    like.textContent = "👍 ";
    const likeSpan = document.createElement("span");
    likeSpan.textContent = String(reactions.likes || 0);
    like.appendChild(likeSpan);

    const dislike = document.createElement(loggedInUser ? "button" : "div");
    if (dislike.tagName === "BUTTON") dislike.type = "button";
    dislike.textContent = "👎 ";
    const dislikeSpan = document.createElement("span");
    dislikeSpan.textContent = String(reactions.dislikes || 0);
    dislike.appendChild(dislikeSpan);

    if (!loggedInUser) {
        result.append(like, dislike);
        return result;
    }

    let reactionState = null; // null, "like", "dislike"
    if (reactions.user_disliked != null) {
        reactionState = reactions.user_disliked ? "dislike" : "like";
    }

    like.onclick = async () => {
        try {
            if (reactionState === "like") {
                await unreact(postID);
                reactions.likes = Math.max(0, (reactions.likes || 0) - 1);
                likeSpan.textContent = String(reactions.likes);
                reactionState = null;
            } else {
                await likePost(postID);
                if (reactionState === "dislike") {
                    reactions.dislikes = Math.max(
                        0,
                        (reactions.dislikes || 0) - 1
                    );
                    dislikeSpan.textContent = String(reactions.dislikes);
                }
                reactions.likes = (reactions.likes || 0) + 1;
                likeSpan.textContent = String(reactions.likes);
                reactionState = "like";
            }
        } catch (err) {
            alert("Failed to update reaction: " + (err.message || err));
        }
    };

    dislike.onclick = async () => {
        try {
            if (reactionState === "dislike") {
                await unreact(postID);
                reactions.dislikes = Math.max(0, (reactions.dislikes || 0) - 1);
                dislikeSpan.textContent = String(reactions.dislikes);
                reactionState = null;
            } else {
                await dislikePost(postID);
                if (reactionState === "like") {
                    reactions.likes = Math.max(0, (reactions.likes || 0) - 1);
                    likeSpan.textContent = String(reactions.likes);
                }
                reactions.dislikes = (reactions.dislikes || 0) + 1;
                dislikeSpan.textContent = String(reactions.dislikes);
                reactionState = "dislike";
            }
        } catch (err) {
            alert("Failed to update reaction: " + (err.message || err));
        }
    };

    result.append(like, dislike);
    return result;
}

function commentDiv(user, body) {
    const nameContainer = document.createElement("div");
    const bodyContainer = document.createElement("div");
    const result = document.createElement("div");
    nameContainer.textContent = user;
    bodyContainer.textContent = body;
    result.appendChild(nameContainer);
    result.appendChild(bodyContainer);
    return result;
}

function tagsDiv(tags) {
    const container = document.createElement("div");
    tags.forEach((tag) => {
        const tagEl = document.createElement("span");
        tagEl.className = "tag";
        tagEl.textContent = tag.name;
        container.appendChild(tagEl);
    });
    return container;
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

setupAuthButton();

renderAndHandle(renderTags, tagContainerID);
renderAndHandle(renderPosts, postContainerID);
