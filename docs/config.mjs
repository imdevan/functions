const stage = process.env.NODE_ENV || "dev"
const isProduction = stage === "production"

export default {
  url: isProduction ? "https://devan.gg" : "http://localhost:4321",
  basePath: isProduction ? "/functions" : "/",
  github: "https://github.com/imdevan/functions/",
  githubDocs: "https://github.com/imdevan/functions/",
  title: "funcs",
  description: "A function manager for your favorite shell",
}
