import { useState } from "react";
import type { FormEvent } from "react";
import type { TopicMessagePosition } from "../gateway/types";
import { topicMessagePositionFromForm, type MessagePositionMode } from "../messages/topicMessagePositionFromForm";
import styles from "./ReadTopicMessagesForm.module.css";

type ReadTopicMessagesFormProps = {
  onRead: (position: TopicMessagePosition) => void;
  onReadLatest: () => void;
};

export function ReadTopicMessagesForm({ onRead, onReadLatest }: ReadTopicMessagesFormProps) {
  const [open, setOpen] = useState(false);
  const [partition, setPartition] = useState("0");
  const [mode, setMode] = useState<MessagePositionMode>("offset");
  const [offset, setOffset] = useState("0");
  const [timestamp, setTimestamp] = useState("0");

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    onRead(topicMessagePositionFromForm(mode, partition, offset, timestamp));
  }

  return (
    <div className={styles.read}>
      <label className={styles.toggle}>
        <input
          type="checkbox"
          checked={open}
          onChange={(event) => {
            setOpen(event.target.checked);
            if (!event.target.checked) {
              onReadLatest();
            }
          }}
        />
        Start from a position
      </label>
      {open ? (
        <form className={styles.row} aria-label="Message position" onSubmit={submit}>
          <label>
            Partition
            <input type="number" step="1" required value={partition} onChange={(event) => setPartition(event.target.value)} />
          </label>
          <label>
            Start from
            <select
              value={mode}
              onChange={(event) => {
                const value = event.target.value;
                if (value === "offset" || value === "timestamp") {
                  setMode(value);
                }
              }}
            >
              <option value="offset">Offset</option>
              <option value="timestamp">Timestamp</option>
            </select>
          </label>
          {mode === "offset" ? (
            <label>
              Offset
              <input type="number" step="1" required value={offset} onChange={(event) => setOffset(event.target.value)} />
            </label>
          ) : (
            <label className={styles.timestamp}>
              Timestamp (Unix milliseconds)
              <input type="number" step="1" required value={timestamp} onChange={(event) => setTimestamp(event.target.value)} />
            </label>
          )}
          <button type="submit">Read messages</button>
          <button type="button" onClick={onReadLatest}>
            Latest messages
          </button>
        </form>
      ) : null}
    </div>
  );
}
