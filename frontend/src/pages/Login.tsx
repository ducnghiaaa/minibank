import { signIn } from "../auth";
import { Logo, Network } from "../components";

export function Login({ failed }: { failed: boolean }) {
  return (
    <div className="login">
      <section className="aurora login-hero">
        <Network />
        <Logo />
        <div className="login-copy">
          <span className="badge">NGÂN HÀNG SỐ</span>
          <h1>
            Ngân hàng của thời đại <span>chuyển đổi số.</span>
          </h1>
          <p>Chuyển tiền trong vài giây, theo dõi chi tiêu mọi lúc, ngay trên thiết bị của bạn.</p>
        </div>
      </section>
      <section className="login-form">
        <div>
          <h2>Chào mừng trở lại</h2>
          <p className="muted">Đăng nhập để tiếp tục</p>
          {failed && <p className="error">Đăng nhập không thành công, bạn thử lại nhé.</p>}
          <button className="btn" onClick={() => signIn()}>
            Đăng nhập
          </button>
          <button className="btn ghost" onClick={() => signIn("signup")}>
            Mở tài khoản
          </button>
        </div>
      </section>
    </div>
  );
}
