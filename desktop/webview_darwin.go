//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework WebKit -framework Foundation
#import <WebKit/WebKit.h>
#include <stdlib.h>

extern void goCookies(char *header);
extern void goCleared(void);

static BOOL matches(NSString *domain, NSString *host) {
	if ([domain isEqualToString:host]) return YES;
	if (![domain hasPrefix:@"."]) return NO;
	return [host hasSuffix:domain] || [host isEqualToString:[domain substringFromIndex:1]];
}

// readCookies collects the cookies the web view would send to host and
// hands them to Go as a Cookie header.
static void readCookies(const char *chost) {
	NSString *host = [NSString stringWithUTF8String:chost];
	dispatch_async(dispatch_get_main_queue(), ^{
		WKHTTPCookieStore *store = [WKWebsiteDataStore defaultDataStore].httpCookieStore;
		[store getAllCookies:^(NSArray<NSHTTPCookie *> *cookies) {
			NSMutableArray *pairs = [NSMutableArray array];
			for (NSHTTPCookie *c in cookies) {
				if (!matches(c.domain, host)) continue;
				[pairs addObject:[NSString stringWithFormat:@"%@=%@", c.name, c.value]];
			}
			goCookies((char *)[[pairs componentsJoinedByString:@"; "] UTF8String]);
		}];
	});
}

// clearCookies deletes the web view's cookies whose domain ends with suffix,
// so the next sign-in starts from the login page.
static void clearCookies(const char *csuffix) {
	NSString *suffix = [NSString stringWithUTF8String:csuffix];
	dispatch_async(dispatch_get_main_queue(), ^{
		WKHTTPCookieStore *store = [WKWebsiteDataStore defaultDataStore].httpCookieStore;
		[store getAllCookies:^(NSArray<NSHTTPCookie *> *cookies) {
			dispatch_group_t group = dispatch_group_create();
			for (NSHTTPCookie *c in cookies) {
				if (![c.domain hasSuffix:suffix]) continue;
				dispatch_group_enter(group);
				[store deleteCookie:c completionHandler:^{ dispatch_group_leave(group); }];
			}
			dispatch_group_notify(group, dispatch_get_main_queue(), ^{ goCleared(); });
		}];
	});
}
*/
import "C"

import (
	"sync"
	"unsafe"
)

var (
	webviewMu sync.Mutex // one cookie operation at a time
	cookieCh  = make(chan string, 1)
	clearedCh = make(chan struct{}, 1)
)

//export goCookies
func goCookies(header *C.char) { cookieCh <- C.GoString(header) }

//export goCleared
func goCleared() { clearedCh <- struct{}{} }

const webviewSupported = true

// webviewCookies returns the Cookie header the login web view would send to
// host. Values never leave the process except to the SberDisk API and the
// secret store.
func webviewCookies(host string) string {
	webviewMu.Lock()
	defer webviewMu.Unlock()

	ch := C.CString(host)
	defer C.free(unsafe.Pointer(ch))

	C.readCookies(ch)

	return <-cookieCh
}

// clearWebviewCookies deletes the web view's cookies for domains ending with
// suffix.
func clearWebviewCookies(suffix string) {
	webviewMu.Lock()
	defer webviewMu.Unlock()

	cs := C.CString(suffix)
	defer C.free(unsafe.Pointer(cs))

	C.clearCookies(cs)
	<-clearedCh
}
