import { useState } from "react";
import type { TopicMessage } from "../gateway/types";
import { displayMessageBytes } from "../messages/displayMessageBytes";
import { exactMessageOffset } from "../messages/exactMessageOffset";
import { formatMessageValue, type MessageValueFormat } from "../messages/formatMessageValue";
import type { MessageLinkContext } from "../messages/messageLink";
import { CopyMessageLink } from "./CopyMessageLink";
import styles from "./MessageWorkspace.module.css";

type MessageInspectorProps = {
  id: string;
  message: TopicMessage;
  messageLinks?: MessageLinkContext;
  verifiedLink?: boolean;
};

export function MessageInspector({ id, message, messageLinks, verifiedLink }: MessageInspectorProps) {
  const [format, setFormat] = useState<MessageValueFormat>("text");
  const bytesFormat = format === "base64" ? "base64" : "text";
  const offset = exactMessageOffset(message);
  const formattedValue = message.value === null ? null : formatMessageValue(message.value, format);
  const heading = verifiedLink ? "Verified linked message" : "Selected message";

  return (
    <section id={id} aria-label={heading} className={styles.inspector}>
      <div className={styles.inspectorHeading}>
        <h4>{heading}</h4>
        <label className={styles.format}>
          Format
          <select
            value={format}
            onChange={(event) => {
              const value = event.target.value;
              if (value === "text" || value === "json" || value === "base64") {
                setFormat(value);
              }
            }}
          >
            <option value="text">Text</option>
            <option value="json">JSON</option>
            <option value="base64">Base64</option>
          </select>
        </label>
      </div>
      <section className={styles.payload} aria-label="Message key">
        <h5>Key</h5>
        <pre>{displayMessageBytes(message.key, bytesFormat)}</pre>
      </section>
      <section className={styles.payload} aria-label="Message value">
        <h5>Value</h5>
        {formattedValue?.invalidJson ? <p role="status">Invalid JSON</p> : null}
        <pre>{formattedValue === null ? "(null)" : formattedValue.value || "(empty)"}</pre>
      </section>
      <section className={styles.payload} aria-label="Message headers">
        <h5>Headers ({message.headers.length})</h5>
        {message.headers.length === 0 ? (
          <p>(none)</p>
        ) : (
          <dl className={styles.headers}>
            {message.headers.map((header, index) => (
              <div key={`${header.key}-${index}`}>
                <dt>{header.key}</dt>
                <dd>{displayMessageBytes(header.value, bytesFormat)}</dd>
              </div>
            ))}
          </dl>
        )}
      </section>
      <div className={styles.footer}>
        <dl className={styles.position} aria-label="Message position">
          <div><dt>Partition</dt><dd>{message.partition}</dd></div>
          <div><dt>Offset</dt><dd>{offset ?? "Exact offset unavailable"}</dd></div>
          <div><dt>Timestamp</dt><dd><time dateTime={message.timestamp}>{new Date(message.timestamp).toLocaleString()}</time></dd></div>
        </dl>
        {messageLinks === undefined ? null : (
          <div className={styles.link}>
            <CopyMessageLink
              key={JSON.stringify([messageLinks.origin, messageLinks.gatewayId, messageLinks.topicName, message.partition, offset])}
              context={messageLinks}
              message={message}
            />
          </div>
        )}
      </div>
    </section>
  );
}
