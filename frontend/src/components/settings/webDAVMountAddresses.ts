export type WebDAVMountAddresses = {
	webAddress: string;
	linuxAddress: string;
};

const defaultMountPath = '/dav/';

const withLeadingSlash = (mountPath: string) => (mountPath.startsWith('/') ? mountPath : `/${mountPath}`);

const toLinuxDavScheme = (webAddress: string) => webAddress.replace(/^http(s?):\/\//, (_, secureSuffix: string) => `dav${secureSuffix}://`);

/**
 * Builds the addresses a client mounts the WebDAV tree from: the http(s) one used by
 * Windows and Android, and the dav(s):// one Linux file managers expect.
 */
export const buildWebDAVMountAddresses = (serverOrigin: string, mountPath?: string): WebDAVMountAddresses => {
	const webAddress = `${serverOrigin.replace(/\/+$/, '')}${withLeadingSlash(mountPath || defaultMountPath)}`;
	return { webAddress, linuxAddress: toLinuxDavScheme(webAddress) };
};
