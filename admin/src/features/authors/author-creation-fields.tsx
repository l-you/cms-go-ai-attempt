import type { ChangeEvent } from "react";
import type { Locale } from "../../generated/graphql.ts";
import type { LocaleRegistry } from "../links/locale-registry.ts";
import { MediaPicker } from "../media/media-picker.tsx";

type FieldsProps = Readonly<{
  registry: LocaleRegistry;
  locale: Locale;
  avatar: string | null;
  locked: boolean;
  onLocale: (event: ChangeEvent<HTMLSelectElement>) => void;
  onAvatar: (id: string | null) => void;
}>;

function AuthorCreationFields(props: FieldsProps) {
  return (
    <fieldset disabled={props.locked}>
      <label>
        Linked CMS user ID
        <input autoComplete="off" name="user" required={true} />
      </label>
      <label>
        Author slug
        <input autoComplete="off" name="slug" required={true} />
      </label>
      <label>
        Author language
        <select name="locale" onChange={props.onLocale} value={props.locale}>
          {props.registry.options.map(({ code, displayName }) => (
            <option key={code} value={code}>
              {displayName}
            </option>
          ))}
        </select>
      </label>
      <label>
        Author name
        <input name="name" required={true} />
      </label>
      <label>
        Biography
        <textarea name="bio" />
      </label>
      <MediaPicker
        label="Author avatar"
        locale={props.locale}
        value={props.avatar}
        disabled={props.locked}
        onChange={props.onAvatar}
      />
    </fieldset>
  );
}

export { AuthorCreationFields };
