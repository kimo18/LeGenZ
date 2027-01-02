import React, { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import "./style.css";

const pages = [
  ["overview", "Overview"],
  ["how", "How to play"],
  ["roles", "Roles"],
  ["modes", "Modes"],
];
const steps = [
  [
    "Win duels",
    "Compete in fast, skill-based mini-game duels to gain the upper hand for your team.",
  ],
  [
    "Break towers",
    "Turn your momentum into map control by taking down the enemy’s towers.",
  ],
  [
    "Destroy the Core",
    "Push through, outplay the enemy, and destroy their Core to claim victory.",
  ],
];
const roles = [
  [
    "Guardian",
    "Top lane",
    "Remember the board, spot small changes and outlast your opponent.",
    "Memory Grid",
    "Which tile was missing from the second pattern?",
  ],
  [
    "Strategist",
    "Chosen route",
    "Plan a route, balance resources and predict your opponent’s next move.",
    "Escape Route",
    "Find a way through the maze before time runs out.",
  ],
  [
    "Scholar",
    "Middle lane",
    "Put your knowledge of history, geography and numbers to the test.",
    "Timeline",
    "Arrange historical events from earliest to latest.",
  ],
  [
    "Duelist",
    "Bottom lane",
    "Race the clock with quick calculations and word puzzles.",
    "Word Scramble",
    "Unscramble the letters before your rival does.",
  ],
  [
    "Tactician",
    "Bottom lane",
    "Read your rival, bluff convincingly and make unexpected connections.",
    "Two Truths, One Lie",
    "Can you pick out the one false statement?",
  ],
];
const modes = [
  [
    "Practice",
    "Learn the map with nine bots. Pause, skip phases and try the mini-games at your own pace.",
  ],
  [
    "Private",
    "Invite friends with a room code, choose your teams and fill the remaining seats with bots.",
  ],
  [
    "Casual",
    "Pick an open seat, choose a role and play without putting your rank on the line.",
  ],
  [
    "Ranked",
    "Bring two full teams. Play five placements for your role, then climb the leaderboard.",
  ],
  [
    "Tournament",
    "Eight teams of five compete in best-of-three series. Win three rounds to take the cup.",
  ],
  [
    "Watch",
    "Enter a room code to follow the towers, the clock and the map from the sidelines.",
  ],
];
const releases = {
  Windows: "LeGenZ-Windows.zip",
  macOS: "LeGenZ-macOS.zip",
  Linux: "LeGenZ-Linux.tar.gz",
};
const platform = /Android|iPhone|iPad/.test(navigator.userAgent)
  ? ""
  : /Win/.test(navigator.platform)
    ? "Windows"
    : /Mac/.test(navigator.platform)
      ? "macOS"
      : /Linux/.test(navigator.platform)
        ? "Linux"
        : "";

function Arrow({ down = false }) {
  return (
    <svg
      width="22"
      height="22"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      aria-hidden="true"
    >
      <path d={down ? "M5 9l7 6 7-6" : "M12 2v14m-6-6 6 6 6-6M3 18v3h18v-3"} />
    </svg>
  );
}
function Brand() {
  return (
    <a className="brand" href="#overview">
      <img src="/assets/crest.svg" alt="" width="46" height="46" />
      LeGenZ
    </a>
  );
}
function Download({ small = false }) {
  const dialog = useRef(null);
  const [error, setError] = useState("");
  async function start(os) {
    setError("");
    const path = "/downloads/" + releases[os];
    try {
      const response = await fetch(path, { method: "HEAD" });
      if (
        !response.ok ||
        !response.headers.get("content-disposition")?.startsWith("attachment")
      )
        throw Error();
      const link = document.createElement("a");
      link.href = path;
      link.download = releases[os];
      link.click();
      dialog.current.close();
    } catch {
      setError(
        "Download unavailable. Please try again when the game host is online.",
      );
    }
  }
  return (
    <>
      <button
        className={"gold " + (small ? "compact" : "")}
        onClick={() => {
          setError("");
          dialog.current.showModal();
        }}
      >
        <Arrow />
        {small ? "Download" : "Download LeGenZ"}
        {!small && <Arrow down />}
      </button>
      <dialog
        ref={dialog}
        aria-label="Download LeGenZ"
        onClick={(e) => {
          if (e.target === dialog.current) dialog.current.close();
        }}
      >
        <div className="picker">
          <button
            className="close"
            aria-label="Close"
            onClick={() => dialog.current.close()}
          >
            ×
          </button>
          <small>DESKTOP GAME</small>
          <h2>Download LeGenZ</h2>
          <p>
            Choose your system. Extract the archive and launch LeGenZ. No editor
            or launcher needed.
          </p>
          {Object.keys(releases)
            .sort((a, b) => Number(b === platform) - Number(a === platform))
            .map((os) => (
              <button className="release" key={os} onClick={() => start(os)}>
                <Arrow />
                {os}
                <span>
                  {os === platform ? "Recommended · " : ""}
                  {os === "Linux" ? "TAR.GZ" : "ZIP"}
                </span>
              </button>
            ))}
          <p className="note">
            The macOS build is unsigned. An internet connection is required to
            play.
          </p>
          {error && <p role="alert">{error}</p>}
        </div>
      </dialog>
    </>
  );
}
function Header() {
  const [active, setActive] = useState("overview");
  const [open, setOpen] = useState(false);
  useEffect(() => {
    const sections = pages.map(([id]) => document.getElementById(id));
    const update = () =>
      setActive(
        scrollY + innerHeight >= document.documentElement.scrollHeight - 2
          ? "modes"
          : sections
              .filter((s) => s.getBoundingClientRect().top <= innerHeight * 0.4)
              .at(-1)?.id || "overview",
      );
    update();
    window.addEventListener("scroll", update, { passive: true });
    return () => window.removeEventListener("scroll", update);
  }, []);
  return (
    <header
      onClick={(e) => {
        if (e.target.closest(".brand,.gold")) setOpen(false);
      }}
      onKeyDown={(e) => {
        if (e.key === "Escape") setOpen(false);
      }}
    >
      <Brand />
      <nav className={open ? "open" : ""}>
        {pages.map(([id, name]) => (
          <a
            key={id}
            href={"#" + id}
            aria-current={id === active ? "location" : undefined}
            onClick={() => setOpen(false)}
          >
            {name}
          </a>
        ))}
      </nav>
      <Download small />
      <button
        className="menu"
        aria-label="Navigation"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        {open ? "×" : "☰"}
      </button>
    </header>
  );
}
function Hero() {
  return (
    <section id="overview">
      <div className="art" aria-hidden="true" />
      <div className="sparks" aria-hidden="true">
        {Array.from({ length: 19 }, (_, i) => (
          <i
            key={i}
            style={{
              left: ((i * 37) % 99) + "%",
              animationDelay: -i * 1.7 + "s",
              animationDuration: 8 + (i % 6) + "s",
            }}
          />
        ))}
      </div>
      <div className="lead">
        <small>5V5 STRATEGY GAME</small>
        <h1>
          Five friends.
          <br />
          <em>One Core.</em>
        </h1>
        <p>
          Win mini-game duels, take down towers and open a path to the enemy
          Core.
        </p>
        <Download />
        <div className="systems">
          Windows <b>/</b> macOS <b>/</b> Linux
        </div>
      </div>
      <a className="scroll" href="#how" aria-label="How to play">
        <Arrow down />
      </a>
    </section>
  );
}
function Roles() {
  const [index, select] = useState(0);
  const [name, lane, detail, game, example] = roles[index];
  return (
    <section id="roles" className="chapter reveal">
      <small>THE FIVE ROLES</small>
      <h2>Choose your role</h2>
      <div className="roster">
        {roles.map(([role], i) => (
          <button
            key={role}
            aria-pressed={i === index}
            onClick={() => select(i)}
          >
            <span
              className="portrait"
              style={{ backgroundPosition: i * 25 + "% 0%" }}
            />
            {role}
          </button>
        ))}
      </div>
      <div className="focus" key={name} aria-live="polite">
        <div>
          <small>{lane}</small>
          <h3>{name}</h3>
          <p>{detail}</p>
        </div>
        <div>
          <small>Mini-game preview</small>
          <h3>{game}</h3>
          <p>{example}</p>
        </div>
      </div>
    </section>
  );
}
function App() {
  useEffect(() => {
    const observer = new IntersectionObserver(
      (entries) =>
        entries.forEach((entry) => {
          if (entry.isIntersecting) {
            entry.target.classList.add("seen");
            observer.unobserve(entry.target);
          }
        }),
      { rootMargin: "0px 0px 50px" },
    );
    document.querySelectorAll(".reveal").forEach((el) => observer.observe(el));
    return () => observer.disconnect();
  }, []);
  return (
    <>
      <Header />
      <main>
        <Hero />
        <section id="how" className="chapter">
          <small>HOW TO PLAY</small>
          <h2>The path to victory</h2>
          <div className="steps">
            {steps.map(([title, description], i) => (
              <article className="reveal" key={title}>
                <div className={"illustration sprite" + i} aria-hidden="true" />
                <h3>{title}</h3>
                <p>{description}</p>
              </article>
            ))}
          </div>
        </section>
        <Roles />
        <section id="modes" className="chapter reveal">
          <small>GAME MODES</small>
          <h2>Find your match</h2>
          <div className="modes">
            {modes.map(([name, description]) => (
              <article key={name}>
                <h3>{name}</h3>
                <p>{description}</p>
              </article>
            ))}
          </div>
        </section>
      </main>
      <footer>
        <Brand />
        <Download />
        <a href="#overview">Back to top ↑</a>
      </footer>
    </>
  );
}
createRoot(document.getElementById("root")).render(<App />);
