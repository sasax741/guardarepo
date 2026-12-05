import { greet } from "../lib/shared";

export function handleRequest(): string {
  return greet();
}
