type CallerFields = { peer: string; phone?: string; name?: string };

export const callDisplayName = (c: CallerFields): string => c.name || c.phone || c.peer;

export const callDisplayPhone = (c: CallerFields): string => c.phone || c.peer;

export const incomingDialogTitle = (c: CallerFields): string =>
  c.name || (c.phone ? c.phone : "Incoming call");
