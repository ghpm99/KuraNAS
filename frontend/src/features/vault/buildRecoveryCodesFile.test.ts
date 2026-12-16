import {
    downloadRecoveryCodes,
    joinRecoveryCodes,
    recoveryCodesFileName,
} from './buildRecoveryCodesFile';

describe('buildRecoveryCodesFile', () => {
    it('joins the codes one per line', () => {
        expect(joinRecoveryCodes(['aaaa-bbbb', 'cccc-dddd'])).toBe('aaaa-bbbb\ncccc-dddd');
    });

    it('downloads the codes as a text file and releases the object url', () => {
        const createObjectUrl = jest.fn(() => 'blob:codes');
        const revokeObjectUrl = jest.fn();
        Object.assign(URL, { createObjectURL: createObjectUrl, revokeObjectURL: revokeObjectUrl });
        const clickSpy = jest
            .spyOn(HTMLAnchorElement.prototype, 'click')
            .mockImplementation(() => undefined);

        downloadRecoveryCodes(['aaaa-bbbb']);

        expect(createObjectUrl).toHaveBeenCalledTimes(1);
        expect(clickSpy).toHaveBeenCalledTimes(1);
        expect(revokeObjectUrl).toHaveBeenCalledWith('blob:codes');
        expect(recoveryCodesFileName).toBe('kuranas-vault-recovery-codes.txt');
        clickSpy.mockRestore();
    });
});
