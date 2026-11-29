import { render } from "preact";
import "./theme/tokens.css";
import { MonitorApp } from "./monitor/MonitorApp";
import { DashboardApp } from "./dashboard/DashboardApp";
import { SettingsApp } from "./settings/SettingsApp";
import { GalleryApp } from "./gallery/GalleryApp";

function Root() {
  const params = new URLSearchParams(window.location.search);
  const view = params.get("view") || "monitor";

  if (view === "dashboard") return <DashboardApp />;
  if (view === "settings") return <SettingsApp />;
  if (view === "gallery") return <GalleryApp />;
  return <MonitorApp />;
}

const el = document.getElementById("app");
if (el) {
  render(<Root />, el);
}
