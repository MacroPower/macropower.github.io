import { defineConfig } from "vitest/config";

// `npm test` runs the theme's suite and the site's own suite, whose files
// sit beside the scripts under assets/js/.
export default defineConfig({
  test: {
    projects: [
      "themes/unity",
      {
        test: {
          name: "site",
          environment: "node",
          dir: import.meta.dirname,
          include: ["assets/js/**/*.test.js"],
        },
      },
    ],
  },
});
