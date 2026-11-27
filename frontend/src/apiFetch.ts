let refreshRequest: Promise<string | null> | null = null;

async function refreshAccessToken(): Promise<string | null> {
    if (!refreshRequest) {
        refreshRequest = (async () => {
            const response = await fetch("/api/refresh", {
                method: "POST",
                credentials: "same-origin",
            });
            if (!response.ok) return null;

            let payload: unknown;
            try {
                payload = await response.json();
            } catch {
                return null;
            }

            if (
                typeof payload !== "object" ||
                payload === null ||
                !("access_token" in payload) ||
                typeof payload.access_token !== "string" ||
                payload.access_token.length === 0
            ) {
                return null;
            }

            return payload.access_token;
        })().finally(() => {
            refreshRequest = null;
        });
    }

    return refreshRequest;
}

function expireSession(): void {
    sessionStorage.removeItem("access_token");
    sessionStorage.removeItem("login_user");
    if (window.location.pathname !== "/login") {
        window.location.assign("/login");
    }
}

export function apiFetch(
    input: RequestInfo | URL,
    init: RequestInit = {}
): Promise<Response> {
    const headers = new Headers(
        input instanceof Request ? input.headers : undefined,
    );
    new Headers(init.headers).forEach((value, key) => headers.set(key, value));

    const accessToken = sessionStorage.getItem("access_token");
    if (accessToken) headers.set("Authorization", `Bearer ${accessToken}`);

    return fetch(input, { ...init, headers }).then(async (response) => {
        if (response.status !== 401 || !accessToken) return response;

        const refreshedToken = await refreshAccessToken();
        if (!refreshedToken) {
            expireSession();
            return response;
        }

        sessionStorage.setItem("access_token", refreshedToken);
        const retryHeaders = new Headers(headers);
        retryHeaders.set("Authorization", `Bearer ${refreshedToken}`);
        const retryResponse = await fetch(input, {
            ...init,
            headers: retryHeaders,
        });

        if (retryResponse.status === 401) expireSession();
        return retryResponse;
    });
}