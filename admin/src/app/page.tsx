import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card.tsx";
import { SessionStatus } from "../features/auth/session-status.tsx";
import { CreateAuthorForm } from "../features/authors/create-author-form.tsx";
import { CreatePostForm } from "../features/editor/create-post-form.tsx";
import { EditPostForm } from "../features/editor/edit-post-form.tsx";
import { CreateExternalLinkForm } from "../features/links/create-external-link-form.tsx";
import { ExternalLinkList } from "../features/links/external-link-list.tsx";
import { CreateTagForm } from "../features/tags/create-tag-form.tsx";
import { TagList } from "../features/tags/tag-list.tsx";

const heading = "Administration";

const sessionHeading = "Session";

function AdminPage() {
  return (
    <>
      <h1>{heading}</h1>
      <Card>
        <CardHeader>
          <CardTitle>{sessionHeading}</CardTitle>
        </CardHeader>
        <CardContent>
          <SessionStatus>
            <CreateTagForm />
            <TagList />
            <CreateAuthorForm />
            <CreatePostForm />
            <EditPostForm />
            <CreateExternalLinkForm />
            <ExternalLinkList />
          </SessionStatus>
        </CardContent>
      </Card>
    </>
  );
}

export { AdminPage as default };
