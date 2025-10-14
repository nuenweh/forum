import {
    getAllPosts,
    getPostComments,
    getPostReactions,
    getPostTags,
    getTags,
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
    const tags = await getTags(); // example result: [{"id":1,"name":"tech"}, {"id":2, "name":"cycling"}]
    const tagContainer = document.getElementById(tagContainerID);
    tagContainer.innerHTML = ""; // Clear previous tags

    const form = document.createElement("form");
    form.id = "tag-form";
    tagContainer.appendChild(form);

    // Add "All" option
    const allOption = document.createElement("input");
    allOption.id = "tag-all";
    allOption.name = "tag";
    allOption.type = "radio";
    allOption.value = "";
    form.appendChild(allOption);

    const allLabel = document.createElement("label");
    allLabel.htmlFor = "tag-all";
    allLabel.textContent = "All";
    form.appendChild(allLabel);

    tags.forEach((tag) => {
        const option = document.createElement("input");
        const tagID = "tag-" + tag.name.trim();
        option.type = "radio";
        option.name = "tag";
        option.id = tagID;
        option.value = tag.name;
        option.textContent = tag.name;
        form.appendChild(option);

        const label = document.createElement("label");
        label.htmlFor = tagID;
        label.textContent = tag.name;
        form.appendChild(label);
    });

    form.onchange = (e) => {
        e.preventDefault();
        renderAndHandle(() => renderPosts(e.target.value), postContainerID);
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

        const reactionsDiv = reactionDiv(post.reactions || 0, 0);
        postDiv.appendChild(reactionsDiv);

        const tagsElement = tagsDiv(post.tags || []);

        const commentsButton = document.createElement("button");
        commentsButton.textContent = `Show Comments (${post.comments.length})`;
        let commentsVisible = false;
        const commentsContainer = document.createElement("div");
        commentsContainer.style.display = "none";

        commentsButton.onclick = () => {
            commentsVisible = !commentsVisible;
            if (commentsVisible) {
                commentsContainer.style.display = "block";
                commentsButton.textContent = `Hide Comments (${post.comments.length})`;
            } else {
                commentsContainer.style.display = "none";
                commentsButton.textContent = `Show Comments (${post.comments.length})`;
            }
        };

        postDiv.appendChild(tagsElement);
        postDiv.appendChild(commentsButton);
        postDiv.appendChild(commentsContainer);

        // Render comments
        post.comments.forEach((comment) => {
            const commentElement = commentDiv(comment.posted_by, comment.body);
            commentsContainer.appendChild(commentElement);
        });
        container.appendChild(postDiv);
    });
}

function reactionDiv(reactions) {
    let result = document.createElement("div");

    let like = document.createElement("button");
    like.textContent = `👍`;
    let likeSpan = document.createElement("span");
    likeSpan.textContent = reactions.likes;
    like.appendChild(likeSpan);

    let dislike = document.createElement("button");
    dislike.textContent = `👎`;
    let dislikeSpan = document.createElement("span");
    dislikeSpan.textContent = reactions.dislikes;
    dislike.appendChild(dislikeSpan);

    result.append(like, dislike);
    return result;
}

function commentDiv(user, body) {
    let nameContainer = document.createElement("div");
    let bodyContainer = document.createElement("div");
    let result = document.createElement("div");
    nameContainer.textContent = user;
    bodyContainer.textContent = body;
    result.appendChild(nameContainer);
    result.appendChild(bodyContainer);
    return result;
}

function tagsDiv(tags) {
    let container = document.createElement("div");
    tags.forEach((tag) => {
        let tagEl = document.createElement("span");
        tagEl.className = "tag";
        tagEl.textContent = tag.name;
        container.appendChild(tagEl);
    });
    return container;
}

async function getPostsJson(tag = "") {
    let posts = await getAllPosts(tag);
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
    const username = localStorage.getItem("username");
    if (username == null) {
        const loginLink = document.createElement("a");
        loginLink.href = "/login";
        loginLink.textContent = "Login";
        container.appendChild(loginLink);
        const signupLink = document.createElement("a");
        signupLink.href = "/register";
        signupLink.textContent = "Sign Up";
        container.appendChild(signupLink);
    } else {
        const logoutButton = document.createElement("button");
        logoutButton.textContent = "Logout";
        logoutButton.onclick = () => {
            localStorage.removeItem("username");
            location.reload();
        };
        container.appendChild(logoutButton);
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

// Call the async renderAndHandle and ignore the returned promise
renderAndHandle(renderTags, tagContainerID);
renderAndHandle(renderPosts, postContainerID);
