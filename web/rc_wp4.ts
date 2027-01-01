// WP4 registration: wire Real Skill Trees lobby renderer and styles.
import { registerLobbyTab } from "./rc_hooks";
import { renderSkills } from "./skills";
import "./skills.css";

registerLobbyTab(renderSkills);
