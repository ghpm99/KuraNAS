const JSDOMEnvironment = require('jest-environment-jsdom').default;

class RequestIgnoringForeignSignal extends Request {
    constructor(input, init = {}) {
        const { signal, ...initWithoutSignal } = init;
        super(input, initWithoutSignal);
        Object.defineProperty(this, 'signal', { value: signal ?? super.signal });
    }
}

class JsdomWithNodeGlobalsEnvironment extends JSDOMEnvironment {
    constructor(...constructorArguments) {
        super(...constructorArguments);
        this.global.Request = RequestIgnoringForeignSignal;
        this.global.Response = Response;
        this.global.Headers = Headers;
        this.global.structuredClone = structuredClone;
    }
}

module.exports = JsdomWithNodeGlobalsEnvironment;
