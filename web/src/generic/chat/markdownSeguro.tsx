import type { Components } from "react-markdown";

/** Markdown del chat: sin imágenes ni enlaces que no sean http(s), para no filtrar datos ni ejecutar nada. */
export const componentesMarkdown: Components = {
  img: ({alt}) => <span>{alt}</span>,
  a: ({href, children}) => href && /^https?:\/\//i.test(href)
    ? <a href={href} target="_blank" rel="noreferrer">{children}</a>
    : <span>{children}</span>,
};
