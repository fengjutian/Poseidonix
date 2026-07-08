//go:build darwin

package main

/*
#include <stdint.h>
#include <dispatch/dispatch.h>

extern void poseidonixDesktopMainHeartbeat(void);

static dispatch_source_t poseidonix_main_heartbeat_timer;

static void poseidonix_main_heartbeat_handler(void *ctx) {
	poseidonixDesktopMainHeartbeat();
}

static void poseidonix_start_main_heartbeat(uint64_t interval_ms) {
	if (poseidonix_main_heartbeat_timer != NULL) {
		return;
	}
	poseidonix_main_heartbeat_timer = dispatch_source_create(DISPATCH_SOURCE_TYPE_TIMER, 0, 0, dispatch_get_main_queue());
	dispatch_set_context(poseidonix_main_heartbeat_timer, NULL);
	dispatch_source_set_event_handler_f(poseidonix_main_heartbeat_timer, poseidonix_main_heartbeat_handler);
	dispatch_source_set_timer(poseidonix_main_heartbeat_timer, dispatch_time(DISPATCH_TIME_NOW, 0), interval_ms * NSEC_PER_MSEC, 100 * NSEC_PER_MSEC);
	dispatch_resume(poseidonix_main_heartbeat_timer);
}

static void poseidonix_stop_main_heartbeat(void) {
	if (poseidonix_main_heartbeat_timer == NULL) {
		return;
	}
	dispatch_source_cancel(poseidonix_main_heartbeat_timer);
	poseidonix_main_heartbeat_timer = NULL;
}
*/
import "C"

import "time"

func mainThreadWatchdogSupported() bool {
	return true
}

func startNativeMainThreadHeartbeat(intervalMS uint64) {
	C.poseidonix_start_main_heartbeat(C.uint64_t(intervalMS))
}

func stopNativeMainThreadHeartbeat() {
	C.poseidonix_stop_main_heartbeat()
}

//export poseidonixDesktopMainHeartbeat
func poseidonixDesktopMainHeartbeat() {
	recordMainThreadHeartbeat(time.Now())
}
