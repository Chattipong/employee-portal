import { HTMLAttributes } from "react";
import clsx from "clsx";

type DivProps = HTMLAttributes<HTMLDivElement>;

/** Surface container. Compose with CardHeader / CardBody / CardFooter. */
const Card = ({ className, ...props }: DivProps) => (
  <div
    className={clsx(
      "bg-light-surface-container-lowest border border-light-outline-variant/60 rounded-lg shadow-sm",
      className,
    )}
    {...props}
  />
);

const CardHeader = ({ className, ...props }: DivProps) => (
  <div
    className={clsx("px-gutter-xl py-gutter-lg border-b border-light-outline-variant/60", className)}
    {...props}
  />
);

const CardTitle = ({ className, ...props }: HTMLAttributes<HTMLHeadingElement>) => (
  <h2 className={clsx("font-title text-title-lg text-light-on-surface", className)} {...props} />
);

const CardBody = ({ className, ...props }: DivProps) => (
  <div className={clsx("p-gutter-xl", className)} {...props} />
);

const CardFooter = ({ className, ...props }: DivProps) => (
  <div
    className={clsx("px-gutter-xl py-gutter-md border-t border-light-outline-variant/60", className)}
    {...props}
  />
);

export { Card, CardHeader, CardTitle, CardBody, CardFooter };
