const apiLink = "/api";

async function apiGet(link) {
    const response = await fetch(`${apiLink}/${link}`);
    if (!response.ok) {
        const err = new Error(
            `GET request failed: ${response.status}: ${
                httpStatusMessages[response.status]
            }`
        );
        err.status = response.status;
        throw err;
    }
    return response.json();
}

async function apiRest(link, obj = null, method = "POST") {
    const options = {
        method,
        headers: { "Content-Type": "application/json" },
    };
    if (obj !== null) options.body = JSON.stringify(obj);

    const response = await fetch(`${apiLink}/${link}`, options);
    if (!response.ok) {
        let error = new Error(
            `${method} request failed with status code ${response.status}: ${
                httpStatusMessages[response.status]
            }`
        );
        error.status = response.status;
        throw error;
    }
    return response.text();
}

/* POSTS */

async function getAllPosts(type = "") {
    return apiGet(`posts?tag=${type}`);
}

async function getPost(id) {
    return apiGet(`posts/${id}`);
}

async function createPost(title, body, tags = []) {
    return apiRest("posts", { title, body, tags });
}

async function updatePost(id, title, body) {
    return apiRest(`posts/${id}`, { title, body }, "PUT");
}

async function deletePost(id) {
    return apiRest(`posts/${id}`, null, "DELETE");
}

/* COMMENTS */

async function getPostComments(postID) {
    return apiGet(`posts/${postID}/comments`);
}

async function createComment(postID, body, parentID) {
    return apiRest(`posts/${postID}/comments`, { body, parent_id: parentID });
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

async function getTags() {
    return apiGet(`tags`);
}

async function getPostTags(postID) {
    return apiGet(`posts/${postID}/tags`);
}

async function getSession() {
    return apiGet(`session`);
}

const httpStatusMessages = {
    200: "OK",
    201: "Created",
    202: "Accepted",
    203: "Non-Authoritative Information",
    204: "No Content",
    205: "Reset Content",
    206: "Partial Content",
    300: "Multiple Choices",
    301: "Moved Permanently",
    302: "Found",
    303: "See Other",
    304: "Not Modified",
    305: "Use Proxy",
    306: "Unused",
    307: "Temporary Redirect",
    400: "Bad Request",
    401: "Unauthorized",
    402: "Payment Required",
    403: "Forbidden",
    404: "Not Found",
    405: "Method Not Allowed",
    406: "Not Acceptable",
    407: "Proxy Authentication Required",
    408: "Request Timeout",
    409: "Conflict",
    410: "Gone",
    411: "Length Required",
    412: "Precondition Required",
    413: "Request Entry Too Large",
    414: "Request-URI Too Long",
    415: "Unsupported Media Type",
    416: "Requested Range Not Satisfiable",
    417: "Expectation Failed",
    418: "I'm a teapot",
    429: "Too Many Requests",
    500: "Internal Server Error",
    501: "Not Implemented",
    502: "Bad Gateway",
    503: "Service Unavailable",
    504: "Gateway Timeout",
    505: "HTTP Version Not Supported",
};

/* EXPORTS */

export {
    createComment,
    createPost,
    deletePost,
    dislikePost,
    getAllPosts,
    getPost,
    getPostComments,
    getPostReactions,
    getPostTags,
    getSession,
    getTags,
    likePost,
    unreact,
    updatePost,
};
