/**
 * Dashboard entry point. Fetches the contract summary from the StateMap API
 * and renders the expiry view. The full timeline (M5) is under development.
 */

const API_BASE = (import.meta as unknown as { env?: Record<string, string> }).env?.VITE_API_BASE ?? 'http://localhost:8080';

const contractId = new URLSearchParams(window.location.search).get('contract');

async function loadSummary(): Promise<void> {
  const summaryEl = document.getElementById('summary');
  const timelineEl = document.getElementById('timeline');
  if (!summaryEl || !timelineEl) return;

  if (!contractId) {
    summaryEl.textContent = 'Add ?contract=<C...> to the URL to inspect a contract.';
    timelineEl.textContent = '';
    return;
  }

  try {
    const resp = await fetch(`${API_BASE}/v1/contracts/${encodeURIComponent(contractId)}/summary`);
    if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
    const summary = (await resp.json()) as {
      total_live: number;
      persistent_live: number;
      temporary_live: number;
      instance_live: number;
      soonest_expiry_ledger: number | null;
    };
    summaryEl.innerHTML = `
      <strong>${contractId}</strong><br/>
      Live entries: ${summary.total_live}
      (persistent ${summary.persistent_live}, temporary ${summary.temporary_live},
      instance ${summary.instance_live})<br/>
      Soonest expiry ledger:
      ${summary.soonest_expiry_ledger ?? '—'}
    `;
    timelineEl.textContent = 'Expiry timeline: coming in M5.';
  } catch (err) {
    summaryEl.textContent = `Failed to reach the StateMap API at ${API_BASE}. Is the server running?`;
    timelineEl.textContent = '';
  }
}

void loadSummary();
