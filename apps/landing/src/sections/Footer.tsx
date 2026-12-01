import { product } from "../product.ts";

/** The giant wordmark behind the ledge, with the mascot on it. */
export function Footer() {
  return (
    <footer className="foot" id="foot">
      <div className="fw" aria-hidden="true">
        <span className="fword">{product}</span>
        <span className="fm">
          <img loading="lazy" src="img/mochi-working.webp" width={240} height={240} alt="" />
        </span>
        <i className="fdot" />
      </div>
      <div className="fledge">
        <div className="band">
          <div className="in">
            <a className="brand" href="#top">
              <img src="img/mochi-icon.webp" alt="" width={30} height={30} />
              {product}
            </a>
            <nav aria-label="Footer">
              <a href="#fleet">Fleet</a>
              <a href="#how">How it works</a>
              <a href="#features">Features</a>
              <a href="#yours">Privacy</a>
            </nav>
          </div>
        </div>
      </div>
    </footer>
  );
}
