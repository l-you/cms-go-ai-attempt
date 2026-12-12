import Link from "next/link";
import { Card, CardContent, CardHeader, CardTitle } from "../../components/ui/card.tsx";
import { LoginForm } from "../../features/auth/login-form.tsx";

const title = "Sign in";
const recovery = "Forgot password?";

function LoginPage() {
  return (
    <Card>
      <CardHeader>
        <CardTitle>{title}</CardTitle>
      </CardHeader>
      <CardContent>
        <LoginForm />
        <p>
          <Link href="/recovery/">{recovery}</Link>
        </p>
      </CardContent>
    </Card>
  );
}

export { LoginPage as default };
