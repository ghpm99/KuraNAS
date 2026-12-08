import { classifyEnvLoadFailure } from './classifyEnvLoadFailure';

describe('components/configWizard/classifyEnvLoadFailure', () => {
    it('classifies a 403 with loopback_only reason as loopbackOnly', () => {
        const error = { response: { status: 403, data: { error: 'x', reason: 'loopback_only' } } };
        expect(classifyEnvLoadFailure(error)).toBe('loopbackOnly');
    });

    it('classifies a whitelist 403 without reason as httpError', () => {
        const error = { response: { status: 403, data: { error: 'x', ip: '10.0.0.2' } } };
        expect(classifyEnvLoadFailure(error)).toBe('httpError');
    });

    it('classifies a 500 as httpError', () => {
        expect(classifyEnvLoadFailure({ response: { status: 500, data: {} } })).toBe('httpError');
    });

    it('classifies a response without body as httpError', () => {
        expect(classifyEnvLoadFailure({ response: { status: 502 } })).toBe('httpError');
    });

    it('classifies an error without response as serverUnreachable', () => {
        expect(classifyEnvLoadFailure(new Error('Network Error'))).toBe('serverUnreachable');
    });

    it('classifies null as serverUnreachable', () => {
        expect(classifyEnvLoadFailure(null)).toBe('serverUnreachable');
    });
});
