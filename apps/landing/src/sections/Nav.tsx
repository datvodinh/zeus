import { Fragment } from "react";
import { Glass } from "../glass/Glass.tsx";
import { product } from "../product.ts";

/** A link to a section of the page. */
export interface SectionLink {
  href: string;
  label: string;
}

/** The floating navigation pill. */
export function Nav({ links }: { links: SectionLink[] }) {
  return (
    <header className="nav band">
      <div className="in">
        <nav aria-label="Sections">
          <a className="brand" href="#top">
            <Glass follow />
            {product}
          </a>{" "}
          {links.map((link) => (
            <Fragment key={link.href}>
              <a className="l" href={link.href}>
                {link.label}
              </a>{" "}
            </Fragment>
          ))}
          <a className="cta" href="#how">
            See it work
          </a>
        </nav>
      </div>
    </header>
  );
}
