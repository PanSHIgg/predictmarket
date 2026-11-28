import { EventTerminal } from "@/components/event-terminal";

export default async function EventPage({ params, searchParams }: {
  params: Promise<{ eventId: string }>;
  searchParams: Promise<{ view?: string | string[]; market?: string | string[] }>;
}) {
  const [{ eventId }, { view, market }] = await Promise.all([params, searchParams]);
  const activeView = view === "trade" || view === "positions" || view === "resolution" ? view : undefined;
  return <EventTerminal eventId={eventId} view={activeView} marketId={typeof market === "string" ? market : undefined} />;
}
