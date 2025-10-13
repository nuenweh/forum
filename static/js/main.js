import {
    getAllPosts,
    getPostComments,
    getPostReactions,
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

    // Add "All" option
    const allOption = document.createElement("input");
    allOption.id = "tag-all";
    allOption.type = "radio";
    allOption.value = "";
    tagContainer.appendChild(allOption);

    const allLabel = document.createElement("label");
    allLabel.htmlFor = "tag-all";
    allLabel.textContent = "All";
    tagContainer.appendChild(allLabel);

    tags.forEach((tag) => {
        const option = document.createElement("input");
        const tagID = "tag-" + tag.name.trim();
        option.type = "radio";
        option.id = tagID;
        option.value = tag.name;
        option.textContent = tag.name;
        tagContainer.appendChild(option);

        const label = document.createElement("label");
        label.htmlFor = tagID;
        label.textContent = tag.name;
        tagContainer.appendChild(label);
    });

    // Optional: re-render posts when tag changes
    tagContainer.onchange = (e) => renderPosts(e.target.value);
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

        // Comments
        const commentsWrapper = document.createElement("div");
        commentsWrapper.className = "comments";
        post.comments.forEach((comment) => {
            const commentEl = commentDiv(comment.posted_by, comment.body);
            commentsWrapper.appendChild(commentEl);
        });

        postDiv.appendChild(commentsWrapper);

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

async function getPostsJson(tag = "") {
    let posts = await getAllPosts(tag);
    await Promise.all(
        posts.map(async (post) => {
            post.comments = await getPostComments(post.id);
            post.reactions = await getPostReactions(post.id);
        })
    );
    return posts;
}

renderTags();
renderPosts();
