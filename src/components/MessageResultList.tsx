import type { TopicMessage } from "../gateway/types";
import { exactMessageOffset } from "../messages/exactMessageOffset";
import { previewMessageBytes } from "../messages/previewMessageBytes";
import styles from "./MessageWorkspace.module.css";

type MessageResultListProps = {
  messages: TopicMessage[];
  selectedIndex: number;
  inspectorId: string;
  onSelect: (message: TopicMessage) => void;
};

export function MessageResultList({ messages, selectedIndex, inspectorId, onSelect }: MessageResultListProps) {
  return (
    <section aria-label="Message results" className={styles.results}>
      <div className={styles.resultHeading}>
        <h4>Results</h4>
        <p>{messages.length} {messages.length === 1 ? "record" : "records"}</p>
      </div>
      <ol className={styles.resultList}>
        {messages.map((message, index) => {
          const offset = exactMessageOffset(message);
          return (
            <li key={offset === undefined ? `${message.partition}-unavailable-${index}` : `${message.partition}-${offset}`}>
              <button
                type="button"
                className={styles.resultButton}
                aria-label={`Inspect record ${index + 1}, partition ${message.partition}, offset ${offset ?? "unavailable"}`}
                aria-controls={inspectorId}
                aria-pressed={selectedIndex === index}
                onClick={() => onSelect(message)}
              >
                <strong className={styles.resultKey}>{previewMessageBytes(message.key)}</strong>
                <span className={styles.resultValue}>{previewMessageBytes(message.value)}</span>
                <span className={styles.resultPosition}>
                  p{message.partition} · {offset ?? "offset unavailable"} ·{" "}
                  <time dateTime={message.timestamp}>{new Date(message.timestamp).toLocaleString()}</time>
                </span>
              </button>
            </li>
          );
        })}
      </ol>
    </section>
  );
}
