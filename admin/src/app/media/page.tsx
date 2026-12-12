import { Card, CardContent } from "../../components/ui/card.tsx";
import { SessionStatus } from "../../features/auth/session-status.tsx";
import { MediaLibrary } from "../../features/media/media-library.tsx";

const title = "Media library";

function MediaPage() {
  return (
    <>
      <h1>{title}</h1>
      <Card data-media-library={true}>
        <CardContent>
          <SessionStatus>
            <MediaLibrary />
          </SessionStatus>
        </CardContent>
      </Card>
    </>
  );
}

export { MediaPage as default };
