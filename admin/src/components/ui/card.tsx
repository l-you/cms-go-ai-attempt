import type { ComponentProps } from "react";

export function Card(props: ComponentProps<"div">) {
  return <div {...props} data-slot="card" />;
}

export function CardHeader(props: ComponentProps<"div">) {
  return <div {...props} data-slot="card-header" />;
}

export function CardTitle(props: ComponentProps<"h2">) {
  return <h2 {...props} data-slot="card-title" />;
}

export function CardContent(props: ComponentProps<"div">) {
  return <div {...props} data-slot="card-content" />;
}
