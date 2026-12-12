import { RecoveryRequest } from "../../features/auth/recovery-request.tsx";

const title = "Verify your email";

function VerificationPage() {
  return (
    <>
      <h1>{title}</h1>
      <RecoveryRequest mode="verification" />
    </>
  );
}

export { VerificationPage as default };
