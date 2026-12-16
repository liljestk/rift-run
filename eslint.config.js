// Enforce module boundaries and readability independently of type checking.
import ts from "typescript-eslint";
export default ts.config(...ts.configs.recommended, {
  rules: {
    "max-lines": ["error", 300],
    "max-lines-per-function": ["error", 60],
    complexity: ["error", 15],
    "max-depth": ["error", 4],
    "max-len": ["error", 160],
    "max-statements-per-line": ["error", { max: 1 }],
    curly: "error",
    "no-empty": "error",
  },
});
