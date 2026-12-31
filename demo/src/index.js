// Answers the page like the Go server does, with made-up readings. Cloudflare
// serves the page's own files before a request gets here.
import { RANGES, dayParts, exportCsv, figures, history, listDevices, spikes, zoneOffset } from './api.js';
import { findDevice } from './readings.js';

// Used when Cloudflare doesn't know the visitor's time zone
const HOME_ZONE = 'America/New_York';

const text = (message, status) => new Response(`${message}\n`, { status });
const json = (body) => Response.json(body, { headers: { 'Cache-Control': 'no-store' } });

// Tells the page every minute that there is a new reading
const stream = () => {
    const encoder = new TextEncoder();
    const body = new ReadableStream({
        start: (controller) => controller.enqueue(encoder.encode(': connected\n\n')),
        async pull(controller) {
            await new Promise((resolve) => setTimeout(resolve, 60_500 - (Date.now() % 60_000)));
            controller.enqueue(encoder.encode('event: update\ndata: {}\n\n'));
        },
    }, { highWaterMark: 0 });
    return new Response(body, { headers: { 'Content-Type': 'text/event-stream', 'Cache-Control': 'no-store' } });
};

const pageOffset = (timeZone, now) => {
    try {
        return zoneOffset(timeZone || 'UTC', now);
    } catch {
        return null;
    }
};

export default {
    async fetch(request) {
        const { pathname, searchParams } = new URL(request.url);
        const route = pathname.match(/^\/api\/v1\/([a-z.]+)$/)?.[1];
        if (!['devices', 'now', 'history', 'spikes', 'dayparts', 'export.csv', 'stream'].includes(route)) return text('404 page not found', 404);
        if (request.method !== 'GET') return text('Method Not Allowed', 405);
        if (route === 'stream') return stream();

        const now = Math.floor(Date.now() / 1000);
        const offset = zoneOffset(request.cf?.timezone ?? HOME_ZONE, now);
        if (route === 'devices') return json(listDevices(now, offset));

        const device = findDevice(searchParams.get('device'));
        if (!device) return text('unknown device', 404);
        if (route === 'now') return json(figures(device, now, offset));
        if (route === 'export.csv') {
            return new Response(exportCsv(device, now, offset), {
                headers: { 'Content-Type': 'text/csv; charset=utf-8', 'Content-Disposition': `attachment; filename="${device.id}.csv"` },
            });
        }
        if (route === 'dayparts') {
            const page = pageOffset(searchParams.get('tz'), now);
            return page === null ? text('unknown time zone', 400) : json(dayParts(device, now, offset, page));
        }
        const range = searchParams.get('range');
        if (!Object.hasOwn(RANGES, range)) return text('range must be 24h, 7d or 30d', 400);
        return json(route === 'history' ? history(device, range, now, offset) : spikes(device, range, now, offset));
    },
};
