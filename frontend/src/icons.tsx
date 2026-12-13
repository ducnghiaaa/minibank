const paths = {
  out: "M12 3v9M7 6a8 8 0 1 0 10 0",
  eye: "M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12ZM12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6Z",
  eyeOff: "M3 3l18 18M10 6c7-2 12 6 12 6a18 18 0 0 1-3 3.6M6 8c-2.6 2-4 4-4 4s4 7 10 7a10 10 0 0 0 4-.9",
  copy: "M10 8h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-8a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2ZM16 4H6a2 2 0 0 0-2 2v10",
  check: "M5 12l5 5 9-10",
  send: "M21 3 10 14M21 3l-7 18-4-7-7-4z",
  clock: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18ZM12 7v5l3 2",
  grid: "M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z",
  arrowIn: "M17 7 7 17M7 8v9h9",
  arrowOut: "M7 17 17 7M8 7h9v9",
};

export type IconName = keyof typeof paths;

export const Icon = ({ name }: { name: IconName }) => (
  <svg className="icon" viewBox="0 0 24 24" aria-hidden="true">
    <path d={paths[name]} />
  </svg>
);
