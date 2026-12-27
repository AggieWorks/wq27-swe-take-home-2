import { expect, it, vi } from "vitest";

it("loads the edit form on a server without the browser FileList global", async () => {
  const original = Object.getOwnPropertyDescriptor(globalThis, "FileList");
  try {
    vi.resetModules();
    Reflect.deleteProperty(globalThis, "FileList");
    expect(typeof FileList).toBe("undefined");
    const modal = await import("./edit-deal-modal");
    expect(modal.default).toBeTypeOf("function");
  } finally {
    if (original) Object.defineProperty(globalThis, "FileList", original);
  }
});
