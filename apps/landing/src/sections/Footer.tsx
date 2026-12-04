import { product } from "../product.ts";
import type { SectionLink } from "./Nav.tsx";

/**
 * The giant wordmark with the mascot on it, and the row of links. The links sit on a ledge under the wordmark,
 * or above it when `linksFirst` is set.
 */
export function Footer({ links, linksFirst = false }: { links: SectionLink[]; linksFirst?: boolean }) {
  const wordmark = (
    <div className="fw" aria-hidden="true">
      <span className="fword">{product}</span>
      <span className="fm">
        <img loading="lazy" src="img/mochi-working.webp" width={240} height={240} alt="" />
      </span>
      <i className="fdot" />
    </div>
  );
  return (
    <footer className="foot" id="foot">
      {linksFirst ? null : wordmark}
      <div className="fledge">
        <div className="band">
          <div className="in">
            <a className="brand" href="#top">
              <img src="img/mochi-icon.webp" alt="" width={30} height={30} />
              {product}
            </a>
            <nav aria-label="Footer">
              {links.map((link) => (
                <a key={link.href} href={link.href}>
                  {link.label}
                </a>
              ))}
            </nav>
          </div>
        </div>
      </div>
      {linksFirst ? wordmark : null}
    </footer>
  );
}
