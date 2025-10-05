const apiLink = "https://hacker-news.firebaseio.com/v0";
const algoliaApiLink = "https://hn.algolia.com/api/v1/search_by_date";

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

async function fetchPollsFromAlgolia(page = 0) {
    const res = await fetch(algoliaApiLink + "?tags=poll&page=" + page);
    const data = await res.json();
    return data.hits;
}

export { getItem, getPage, getStories };
