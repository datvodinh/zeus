import { createContext, useContext } from "react";

/** Where a page is drawn in the wide window, which decides its bar: "main" the window's own, "pane" the one of the
 * pane beside the chat, "embedded" none (a page inside another that draws its own head). The phone ignores it. */
export type Place = "main" | "pane" | "embedded";

export const PlaceContext = createContext<Place>("main");

export const usePlace = () => useContext(PlaceContext);
