export const recoveryCodesFileName = 'kuranas-vault-recovery-codes.txt';

export const joinRecoveryCodes = (recoveryCodes: string[]): string => recoveryCodes.join('\n');

export const downloadRecoveryCodes = (recoveryCodes: string[]): void => {
    const codesFile = new Blob([`${joinRecoveryCodes(recoveryCodes)}\n`], {
        type: 'text/plain;charset=utf-8',
    });
    const fileUrl = URL.createObjectURL(codesFile);
    const link = document.createElement('a');
    link.href = fileUrl;
    link.download = recoveryCodesFileName;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(fileUrl);
};
