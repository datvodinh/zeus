import { createContext, useContext } from "react";

/**
 * Where a page is drawn in the wide window, which decides its bar (mac-spec, The window): "main" draws the toolbar
 * line with the title centered, "pane" a row at the top of the pane beside the chat, "embedded" no bar at all (a tab
 * of the Overview, a page inside Settings or Machines that draws its own head). The phone ignores it.
 */
export type Place = "main" | "pane" | "embedded";

export const PlaceContext = createContext<Place>("main");

export const usePlace = () => useContext(PlaceContext);
