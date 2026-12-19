import ReactMarkdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";

// The renderers are built per render: the checkbox renderer numbers the task
// list items with a counter that restarts on every render.
// oxlint-disable react/no-unstable-nested-components, react/immutability
export function Markdown({
  text,
  onToggle,
  skipHtml,
}: {
  text: string;
  onToggle?: (index: number, checked: boolean) => void;
  skipHtml?: boolean;
}) {
  let box = 0;
  const components: Components = {
    h1: (p) => <h3 className="mt-1.5 text-[15px] font-semibold text-ink-strong" {...p} />,
    h2: (p) => <h3 className="mt-1.5 text-[15px] font-semibold text-ink-strong" {...p} />,
    h3: (p) => <h3 className="mt-1.5 text-[15px] font-semibold text-ink-strong" {...p} />,
    p: (p) => <p className="m-0" {...p} />,
    ul: ({ className, ...p }) => (
      <ul
        className={
          className?.includes("contains-task-list")
            ? "m-0 flex list-none flex-col gap-1.5 p-0"
            : "m-0 list-disc pl-5"
        }
        {...p}
      />
    ),
    ol: (p) => <ol className="m-0 list-decimal pl-5" {...p} />,
    li: ({ className, ...p }) => (
      <li
        className={className?.includes("task-list-item") ? "flex items-center gap-2.5" : undefined}
        {...p}
      />
    ),
    a: (p) => <a target="_blank" rel="noreferrer" className="text-accent underline" {...p} />,
    code: ({ className, ...p }) => (
      <code className={"font-mono text-[13.5px] text-ink-soft " + (className ?? "")} {...p} />
    ),
    pre: (p) => (
      <pre className="m-0 overflow-x-auto rounded-md border border-line bg-panel p-3" {...p} />
    ),
    // Raw HTML is not rendered, so the only inputs are GFM task list checkboxes.
    input: ({ checked }) => {
      const i = box++;
      return (
        <input
          type="checkbox"
          checked={!!checked}
          disabled={!onToggle}
          onChange={(e) => onToggle?.(i, e.target.checked)}
          className="m-0 size-[15px] flex-none accent-accent"
        />
      );
    },
  };
  return (
    <div className="flex flex-col gap-2.5 text-[15px] leading-[1.7] text-ink-body">
      <ReactMarkdown remarkPlugins={[remarkGfm]} components={components} skipHtml={skipHtml}>
        {text}
      </ReactMarkdown>
    </div>
  );
}
