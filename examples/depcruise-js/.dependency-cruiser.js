module.exports = {
  forbidden: [
    {
      name: "no-api-to-infra",
      severity: "error",
      from: { path: "^src/api" },
      to: { path: "^src/infra" },
    },
  ],
  options: {
    doNotFollow: { path: "node_modules" },
  },
};
