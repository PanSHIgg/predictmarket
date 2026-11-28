import { EventTerminal } from "@/components/event-terminal";

export default async function EventPage({ params }: { params: Promise<{ eventId: string }> }) {
  const { eventId } = await params;
  return <EventTerminal eventId={eventId} />;
}
