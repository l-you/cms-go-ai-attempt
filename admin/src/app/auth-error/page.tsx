import { AuthErrorStatus } from "../../features/auth/auth-error-status.tsx";

const heading = "Sign-in error";
const signIn = "Back to sign in";

function AuthErrorPage() {
  return (
    <>
      <h1>{heading}</h1>
      <AuthErrorStatus />
      <p>
        <a href="/admin/login/">{signIn}</a>
      </p>
    </>
  );
}

export { AuthErrorPage as default };
