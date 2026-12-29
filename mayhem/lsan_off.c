/* Leak detection off at build time (SPEC 6.2 item 15); ASan stays on. */
int __lsan_is_turned_off(void) { return 1; }
