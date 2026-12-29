import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import Search from "@/components/search";

const router = vi.hoisted(() => ({ push: vi.fn(), replace: vi.fn() }));
vi.mock("next/navigation", () => ({
  useRouter: () => router,
  useSearchParams: () => new URLSearchParams(window.location.search),
}));
vi.mock("@/lib/analytics", () => ({ captureAnalytics: vi.fn() }));

afterEach(() => {
  vi.unstubAllGlobals();
  cleanup();
  window.history.replaceState(null, "", "/");
  vi.clearAllMocks();
});

it("clears a no-results search when only spaces are submitted", () => {
  window.history.replaceState(null, "", "/?search=missing987654");
  render(<Search />);
  const field = screen.getByRole<HTMLInputElement>("textbox");
  expect(field.value).toBe("missing987654");
  fireEvent.change(field, { target: { value: "   " } });
  const assign = vi.fn();
  vi.stubGlobal("location", { ...window.location, assign });
  expect(fireEvent.submit(field.form!)).toBe(false);
  expect(assign).toHaveBeenCalledWith("/");
  expect(router.push).not.toHaveBeenCalled();
  expect(router.replace).not.toHaveBeenCalled();
  expect(field.value).toBe("");
});

it("keeps nonempty searches on the client router", () => {
  render(<Search />);
  const field = screen.getByRole<HTMLInputElement>("textbox");
  fireEvent.change(field, { target: { value: "Fluffy" } });
  expect(fireEvent.submit(field.form!)).toBe(false);
  expect(router.replace).toHaveBeenCalledWith("/?search=Fluffy");
});
