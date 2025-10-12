const apiLink = "/api";

async function apiGet(link) {
    const response = await fetch(`${apiLink}/${link}`);
    if (!response.ok) throw new Error(`GET ${link} failed: ${response.status}`);
    return response.json();
}

async function apiRest(link, obj = null, method = "POST") {
    const options = {
        method,
        headers: { "Content-Type": "application/json" },
    };
    if (obj !== null) options.body = JSON.stringify(obj);

    const response = await fetch(`${apiLink}/${link}`, options);
    if (!response.ok)
        throw new Error(`${method} ${link} failed: ${response.status}`);
    return response.json();
}

/* POSTS */

async function getAllPosts(type = "") {
    return apiGet(`posts?tag=${type}`);
}

async function getPost(id) {
    return apiGet(`posts/${id}`);
}

async function createPost(title, body, posted_by) {
    return apiRest("posts", { title, body, posted_by });
}

async function updatePost(id, title, body) {
    return apiRest(`posts/${id}`, { title, body }, "PUT");
}

async function patchPost(id, data) {
    return apiRest(`posts/${id}`, data, "PATCH");
}

async function deletePost(id) {
    return apiRest(`posts/${id}`, null, "DELETE");
}

/* COMMENTS */

async function getPostComments(postID) {
    return apiGet(`posts/${postID}/comments`);
}

async function createComment(postID, body, posted_by) {
    return apiRest(`posts/${postID}/comments`, { body, posted_by });
}

async function updateComment(id, body) {
    return apiRest(`comments/${id}`, { body }, "PUT");
}

async function patchComment(id, data) {
    return apiRest(`comments/${id}`, data, "PATCH");
}

async function deleteComment(id) {
    return apiRest(`comments/${id}`, null, "DELETE");
}

/* REACTIONS */

async function getPostReactions(postID) {
    return apiGet(`posts/${postID}/reactions`);
}

async function likePost(postID, user_id) {
    return apiRest(`posts/${postID}/reactions`, { is_dislike: false });
}

async function dislikePost(postID, user_id) {
    return apiRest(`posts/${postID}/reactions`, { is_dislike: true });
}

async function unreact(postID, user_id) {
    return apiRest(`posts/${postID}/reactions`, null, "DELETE");
}

/* EXPORTS */

export {
    createComment,
    createPost,
    deleteComment,
    deletePost,
    dislikePost,
    getAllPosts,
    getPost,
    getPostComments,
    getPostReactions,
    likePost,
    patchComment,
    patchPost,
    unreact,
    updateComment,
    updatePost,
};
