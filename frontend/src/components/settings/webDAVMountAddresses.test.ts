import { buildWebDAVMountAddresses } from './webDAVMountAddresses';

describe('buildWebDAVMountAddresses', () => {
	it('joins the server origin with the mount path and offers the dav:// form for Linux', () => {
		expect(buildWebDAVMountAddresses('http://192.168.0.10:8000', '/dav/')).toEqual({
			webAddress: 'http://192.168.0.10:8000/dav/',
			linuxAddress: 'dav://192.168.0.10:8000/dav/',
		});
	});

	it('maps https to davs', () => {
		expect(buildWebDAVMountAddresses('https://nas.local', '/dav/').linuxAddress).toBe('davs://nas.local/dav/');
	});

	it('falls back to /dav/ when the server omits the path and tolerates a path without leading slash', () => {
		expect(buildWebDAVMountAddresses('http://nas:8000/').webAddress).toBe('http://nas:8000/dav/');
		expect(buildWebDAVMountAddresses('http://nas:8000', 'dav/').webAddress).toBe('http://nas:8000/dav/');
	});
});
