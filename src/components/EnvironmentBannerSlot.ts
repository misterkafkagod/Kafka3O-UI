import { createContext } from "react";

// EnvironmentBannerSlot is the place right below the app header where a cluster's Production and emergency mode
// banner is shown (F72). Outside the app shell it is null and the banner stays where the page renders it.
export const EnvironmentBannerSlot = createContext<HTMLElement | null>(null);
