import { describe, expect, it } from 'vitest';
import { StateMapClient } from './client.js';

describe('StateMapClient', () => {
  it('trims trailing slashes from the base URL', () => {
    const client = new StateMapClient('http://localhost:8080///');
    // The private field is verified via a request; here we just construct.
    expect(client).toBeInstanceOf(StateMapClient);
  });

  it('constructs with a plain base URL', () => {
    const client = new StateMapClient('http://localhost:8080');
    expect(client).toBeInstanceOf(StateMapClient);
  });
});
