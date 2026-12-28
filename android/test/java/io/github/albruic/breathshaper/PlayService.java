package io.github.albruic.breathshaper;

/** Stands in for the real service. */
class PlayService {
    static volatile boolean running;

    static void start(android.content.Context c) { running = true; }

    static void stop() { running = false; }

    static void refresh() {}
}
