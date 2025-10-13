import {
    getAllPosts,
    getPostComments,
    getPostReactions,
    getPostTags,
    getTags,
} from "./api.js";

const postContainerID = "post-container";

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
    const tagContainer = document.getElementById("category-select"); // this is a div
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
        renderPosts(e.target.value);
    };
}

async function renderPosts(tag = "") {
    const container = document.getElementById(postContainerID);
    container.innerHTML = ""; // clear existing content

    const posts = await getPostsJson(tag);

    posts.forEach((post) => {
        // Post wrapper
        const postDiv = document.createElement("div");
        postDiv.className = "post";

        // Post title and body
        const title = document.createElement("h3");
        title.textContent = post.title;
        const body = document.createElement("p");
        body.textContent = post.body;

        postDiv.append(title, body);

        // Reactions
        const reactionsDiv = reactionDiv(post.reactions || 0, 0); // adjust dislike if needed
        postDiv.appendChild(reactionsDiv);

        // Tags
        const tagsElement = tagsDiv(post.tags || []);

        // Show comments button
        const commentsButton = document.createElement("button");
        commentsButton.textContent = `Show Comments (${post.comments.length})`;
        let commentsVisible = false;
        const commentsContainer = document.createElement("div");
        commentsContainer.style.display = "none"; // initially hidden

        commentsButton.onclick = () => {
            commentsVisible = !commentsVisible;
            commentsContainer.style.display = commentsVisible
                ? "block"
                : "none";
            commentsButton.textContent = commentsVisible
                ? `Hide Comments (${post.comments.length})`
                : `Show Comments (${post.comments.length})`;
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

renderTags();
renderPosts();
