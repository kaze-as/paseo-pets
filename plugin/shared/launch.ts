import { defineRpc } from "@getpaseo/plugin";
import { z } from "zod";

export const launchRpc = defineRpc({
  name: "pets.launch",
  input: z.object({}),
  output: z.object({
    status: z.enum(["started", "running", "missing"]),
    path: z.string(),
  }),
});
