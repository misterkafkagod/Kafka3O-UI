import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { ReadTopicMessagesForm } from "./ReadTopicMessagesForm";

describe("ReadTopicMessagesForm", () => {
  it("shows no position controls until asked for", async () => {
    const user = userEvent.setup();
    render(<ReadTopicMessagesForm onRead={() => {}} onReadLatest={() => {}} />);

    const toggle = screen.getByRole("checkbox", { name: "Start from a position" });
    expect((toggle as HTMLInputElement).checked).toBe(false);
    expect(screen.queryByRole("spinbutton")).toBeNull();
    expect(screen.queryByRole("button", { name: "Read messages" })).toBeNull();
    await user.click(toggle);
    expect(screen.getByRole("form", { name: "Message position" })).toBeDefined();
    expect(screen.getByRole("spinbutton", { name: "Partition" })).toBeDefined();
    expect(screen.getByRole("spinbutton", { name: "Offset" })).toBeDefined();
  });

  it("submits a partition and offset", async () => {
    const user = userEvent.setup();
    const onRead = vi.fn();
    render(<ReadTopicMessagesForm onRead={onRead} onReadLatest={() => {}} />);
    await user.click(screen.getByRole("checkbox", { name: "Start from a position" }));
    await user.clear(screen.getByRole("spinbutton", { name: "Partition" }));
    await user.type(screen.getByRole("spinbutton", { name: "Partition" }), "2");
    await user.clear(screen.getByRole("spinbutton", { name: "Offset" }));
    await user.type(screen.getByRole("spinbutton", { name: "Offset" }), "17");
    await user.click(screen.getByRole("button", { name: "Read messages" }));

    expect(onRead).toHaveBeenCalledWith({ partition: 2, offset: 17 });
  });

  it("submits a partition and timestamp", async () => {
    const user = userEvent.setup();
    const onRead = vi.fn();
    render(<ReadTopicMessagesForm onRead={onRead} onReadLatest={() => {}} />);
    await user.click(screen.getByRole("checkbox", { name: "Start from a position" }));
    await user.selectOptions(screen.getByRole("combobox", { name: "Start from" }), "timestamp");
    expect(screen.queryByRole("spinbutton", { name: "Offset" })).toBeNull();
    await user.clear(screen.getByRole("spinbutton", { name: "Partition" }));
    await user.type(screen.getByRole("spinbutton", { name: "Partition" }), "1");
    await user.clear(screen.getByRole("spinbutton", { name: "Timestamp (Unix milliseconds)" }));
    await user.type(screen.getByRole("spinbutton", { name: "Timestamp (Unix milliseconds)" }), "1700000000123");
    await user.click(screen.getByRole("button", { name: "Read messages" }));

    expect(onRead).toHaveBeenCalledWith({ partition: 1, timestamp: 1700000000123 });
  });

  it("returns to the latest messages with the button or by unchecking", async () => {
    const user = userEvent.setup();
    const onReadLatest = vi.fn();
    render(<ReadTopicMessagesForm onRead={() => {}} onReadLatest={onReadLatest} />);
    const toggle = screen.getByRole("checkbox", { name: "Start from a position" });

    await user.click(toggle);
    expect(onReadLatest).not.toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: "Latest messages" }));
    expect(onReadLatest).toHaveBeenCalledTimes(1);
    await user.click(toggle);
    expect(onReadLatest).toHaveBeenCalledTimes(2);
    expect(screen.queryByRole("form", { name: "Message position" })).toBeNull();
  });
});
