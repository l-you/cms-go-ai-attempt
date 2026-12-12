import { RecoveryRequest } from "../../features/auth/recovery-request.tsx";

const title = "Reset your password";

function RecoveryPage() {
  return (
    <>
      <h1>{title}</h1>
      <RecoveryRequest mode="recovery" />
    </>
  );
}

export { RecoveryPage as default };
