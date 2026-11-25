import { useState, type FormEvent } from "react";

type LoginPageProps = {
  onLogin: (user: LoginUser, accessToken: string) => void;
};

export type LoginUser = {
  id: number;
  username: string;
  full_name: string;
  must_change_password: boolean;
};

type LoginResponse = {
  access_token: string;
  token_type: string;
  expires_in: number;
  user: LoginUser;
};

function ShieldIcon() {
  return (
    <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10Z" />
      <path d="m9 12 2 2 4-4" />
    </svg>
  );
}

function UserIcon() {
  return (
    <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="M20 21a8 8 0 0 0-16 0" />
      <circle cx="12" cy="7" r="4" />
    </svg>
  );
}

function LockIcon() {
  return (
    <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <rect x="3" y="11" width="18" height="10" rx="2" />
      <path d="M7 11V7a5 5 0 0 1 10 0v4" />
    </svg>
  );
}

function EyeIcon({ hidden }: { hidden: boolean }) {
  return (
    <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="M2 12s3.5-6 10-6 10 6 10 6-3.5 6-10 6S2 12 2 12Z" />
      <circle cx="12" cy="12" r="3" />
      {hidden && <path d="m3 21 18-18" />}
    </svg>
  );
}

export default function LoginPage({ onLogin }: LoginPageProps) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [remember, setRemember] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setError("");

    if (!username.trim() || !password) {
      setError("Vui lòng nhập tên đăng nhập và mật khẩu.");
      return;
    }

    setLoading(true);
    try {
      const response = await fetch("/api/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ username: username.trim(), password }),
      });

      if (!response.ok) {
        const body = await response.json().catch(() => null);
        setError(body?.error ?? "Tên đăng nhập hoặc mật khẩu không đúng.");
        return;
      }

      const data = (await response.json()) as LoginResponse;
      onLogin(data.user, data.access_token);
    } catch {
      setError("Không thể kết nối đến máy chủ. Vui lòng thử lại.");
    } finally {
      setLoading(false);
    }
  };

  return (
    <main className="login-page">
      <section className="login-brand-panel" aria-label="Thông tin hệ thống">
        <div className="login-brand-glow login-brand-glow-one" />
        <div className="login-brand-glow login-brand-glow-two" />

        <div className="login-brand-content">
          <div className="login-brand-mark">
            <ShieldIcon />
          </div>
          <div>
            <p className="login-brand-kicker">CỔNG QUẢN TRỊ</p>
            <h1>Phòng chống<br />Vũ khí hủy diệt hàng loạt</h1>
          </div>
        </div>

        <div className="login-brand-footer">
          <span className="login-system-status">
            <span className="login-status-dot" />
            Hệ thống hoạt động ổn định
          </span>
          <p>Quản lý dữ liệu, tài liệu và hàng hóa lưỡng dụng tập trung.</p>
        </div>
      </section>

      <section className="login-form-panel">
        <div className="login-form-wrap">
          <div className="login-mobile-brand">
            <div className="login-brand-mark small">
              <ShieldIcon />
            </div>
            <span>VKHDHL</span>
          </div>

          <div className="login-heading">
            <p>Xin chào</p>
            <h2>Đăng nhập hệ thống</h2>
            <span>Sử dụng tài khoản được cấp để tiếp tục.</span>
          </div>

          <form className="login-form" onSubmit={handleSubmit}>
            <label htmlFor="login-username">Tên đăng nhập</label>
            <div className="login-input-wrap">
              <UserIcon />
              <input
                id="login-username"
                name="username"
                type="text"
                value={username}
                onChange={(event) => setUsername(event.target.value)}
                placeholder="Nhập tên đăng nhập"
                autoComplete="username"
                disabled={loading}
              />
            </div>

            <label htmlFor="login-password">Mật khẩu</label>
            <div className="login-input-wrap">
              <LockIcon />
              <input
                id="login-password"
                name="password"
                type={showPassword ? "text" : "password"}
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                placeholder="Nhập mật khẩu"
                autoComplete="current-password"
                disabled={loading}
              />
              <button
                type="button"
                className="login-password-toggle"
                onClick={() => setShowPassword((current) => !current)}
                aria-label={showPassword ? "Ẩn mật khẩu" : "Hiện mật khẩu"}
              >
                <EyeIcon hidden={showPassword} />
              </button>
            </div>

            <div className="login-form-options">
              <label className="login-check">
                <input
                  type="checkbox"
                  checked={remember}
                  onChange={(event) => setRemember(event.target.checked)}
                />
                <span>Ghi nhớ đăng nhập</span>
              </label>
              <button type="button" className="login-link-button">
                Quên mật khẩu?
              </button>
            </div>

            {error && (
              <div className="login-error" role="alert">
                {error}
              </div>
            )}

            <button className="login-submit" type="submit" disabled={loading}>
              {loading ? "Đang đăng nhập..." : "Đăng nhập"}
            </button>
          </form>

          <p className="login-support">
            Cần hỗ trợ? Liên hệ <a href="mailto:hotro@vkhdhl.gov.vn">Bộ phận kỹ thuật</a>
          </p>
        </div>
      </section>
    </main>
  );
}
