import { product } from "../product.ts";

/** The floating navigation pill. */
export function Nav() {
  return (
    <header className="nav band">
      <div className="in">
        <nav aria-label="Sections">
          <a className="brand" href="#top">
            <img src="img/mochi-icon.webp" alt="" width={30} height={30} />
            {product}
          </a>{" "}
          <a className="l" href="#fleet">
            Fleet
          </a>{" "}
          <a className="l" href="#how">
            How it works
          </a>{" "}
          <a className="l" href="#features">
            Features
          </a>{" "}
          <a className="l" href="#yours">
            Privacy
          </a>{" "}
          <a className="cta" href="#how">
            See it work
          </a>
        </nav>
      </div>
    </header>
  );
}
