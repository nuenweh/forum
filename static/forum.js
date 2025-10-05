const apiLink = "/api";
async function getItem(id, cache = {}) {
    let data = cache[id];
    if (data !== undefined) {
        return data;
    }
    const response = await fetch(`${apiLink}/item/${id}.json`);
    if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
    }
    let json = response.json();
    cache[id] = json;
    return json;
}

async function getStories(type) {
    const response = await fetch(`${apiLink}/${type}stories.json`);
    if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
    }
    return response.json();
}

async function getPage(type, start, stop, cache) {
    const stories = await getStories(type);
    const ids = stories.slice(start, stop);
    const items = await Promise.all(ids.map((id) => getItem(id, cache)));
    return items;
}

export { getItem, getPage, getStories };
