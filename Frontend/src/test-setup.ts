import '@angular/compiler';
import { getTestBed } from '@angular/core/testing';
import { BrowserTestingModule, platformBrowserTesting } from '@angular/platform-browser/testing';

declare global {
  var __korpAngularTestEnvInitialized__: boolean | undefined;
}

if (!globalThis.__korpAngularTestEnvInitialized__) {
  getTestBed().initTestEnvironment(BrowserTestingModule, platformBrowserTesting());
  globalThis.__korpAngularTestEnvInitialized__ = true;
}
