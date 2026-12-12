import { RecoveryRequest } from "../../features/auth/recovery-request.tsx";

const title = "Set a new password";

function AccountPage() {
  return (
    <>
      <h1>{title}</h1>
      <RecoveryRequest mode="settings" />
    </>
  );
}

export { AccountPage as default };
