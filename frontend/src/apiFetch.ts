export function apiFetch(
    input: RequestInfo | URL,
    init: RequestInit = {}
): Promise<Response> {
    // 1. Lấy access token đã lưu khi đăng nhập
    const accessToken = sessionStorage.getItem("access_token");

    // 2. Giữ nguyên các header của request
    const headers = new Headers(init.headers);

    // 3. Đính kèm JWT nếu có
    if (accessToken) {
        headers.set("Authorization", `Bearer ${accessToken}`);
    }

    // 4. Gửi request đến backend
    return fetch(input, {
        ...init,
        headers,
    });
}