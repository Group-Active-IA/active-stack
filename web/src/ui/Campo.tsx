import type { ComponentPropsWithRef, ReactNode } from "react";
import "../../../design-system/fields.css";

type Props = { etiqueta?: ReactNode } & (
  | ({ como?: "input" } & ComponentPropsWithRef<"input">)
  | ({ como: "select" } & ComponentPropsWithRef<"select">)
  | ({ como: "textarea" } & ComponentPropsWithRef<"textarea">)
);

export function Campo({ etiqueta, className, ...props }: Props) {
  const clase = className ? `as-field-control ${className}` : "as-field-control";
  let control: ReactNode;

  switch (props.como) {
    case "select": {
      const { como, ...select } = props;
      control = <select {...select} className={clase} />;
      break;
    }
    case "textarea": {
      const { como, ...textarea } = props;
      control = <textarea {...textarea} className={clase} />;
      break;
    }
    default: {
      const { como, ...input } = props;
      control = <input {...input} className={clase} />;
    }
  }

  if (etiqueta == null) return control;
  return <label className="as-field"><span>{etiqueta}</span>{control}</label>;
}
