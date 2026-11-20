export async function apiErrorMessage(
  response: Response,
  fallback: string,
): Promise<string> {
  const message = (await response.text()).trim();
  const userMessage = message
    .replace(
      /^(?:(?:Dữ liệu không hợp lệ|Không tìm thấy dữ liệu|Xung đột dữ liệu|Lỗi máy chủ|Lỗi API)\s*\(\d{3}\)\s*:\s*|\d{3}\s*[:\-]\s*)/i,
      "",
    )
    .trim();

  return userMessage || fallback;
}
