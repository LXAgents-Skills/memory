const API_URL = process.env.API_URL || "http://localhost:8080";
fetch(`${API_URL}/v1/items`).then((r) => r.json()).then(console.log);
