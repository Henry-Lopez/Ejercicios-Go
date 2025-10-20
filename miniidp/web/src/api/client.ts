const BASE_URL = "http://localhost:8080";

export async function apiFetch(
    path: string,
    options: RequestInit = {}
): Promise<any> {
    const res = await fetch(`${BASE_URL}${path}`, {
        credentials: "include", // incluye cookies (refresh_token)
        headers: {
            "Content-Type": "application/json",
            ...(options.headers || {}),
        },
        ...options,
    });

    if (!res.ok) {
        const text = await res.text();
        throw new Error(`HTTP ${res.status}: ${text}`);
    }

    try {
        return await res.json();
    } catch {
        return {};
    }
}
