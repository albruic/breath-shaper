import javassist.*;

/**
 * Used by build-ubuntu.sh only. Ubuntu packages the Java API of Android 6 (level 23). This adds
 * the few newer methods that Breath Shaper calls, as empty declarations to compile against. The
 * real ones are on the phone; nothing made here goes into the app.
 */
public class NewerApi {
    static ClassPool pool = new ClassPool(true);

    static void method(String cls, String src) throws Exception {
        CtClass c = pool.get(cls);
        c.addMethod(CtNewMethod.make(src, c));
    }

    public static void main(String[] a) throws Exception {
        pool.insertClassPath(a[0]);
        String out = a[1];
        CtClass ch = pool.makeClass("android.app.NotificationChannel");
        ch.addConstructor(CtNewConstructor.make(
                "public NotificationChannel(String id, CharSequence name, int importance) {}", ch));
        ch.addMethod(CtNewMethod.make("public void setShowBadge(boolean b) {}", ch));
        CtClass nm = pool.get("android.app.NotificationManager"); // level 26
        nm.addMethod(CtNewMethod.make(
                "public void createNotificationChannel(android.app.NotificationChannel c) {}", nm));
        CtField f = new CtField(CtClass.intType, "IMPORTANCE_LOW", nm); // level 24
        f.setModifiers(Modifier.PUBLIC | Modifier.STATIC | Modifier.FINAL);
        nm.addField(f, CtField.Initializer.constant(2));
        CtClass nb = pool.get("android.app.Notification$Builder"); // level 26
        nb.addConstructor(CtNewConstructor.make(
                "public Builder(android.content.Context c, String channel) { this(c); }", nb));
        CtClass ctx = pool.get("android.content.Context"); // level 26
        ctx.addMethod(CtNewMethod.make(
                "public android.content.ComponentName startForegroundService(android.content.Intent i) { return null; }", ctx));
        CtClass wvc = pool.get("android.webkit.WebViewClient"); // level 24
        wvc.addMethod(CtNewMethod.make(
                "public boolean shouldOverrideUrlLoading(android.webkit.WebView v, android.webkit.WebResourceRequest r) { return false; }", wvc));
        for (CtClass c : new CtClass[] {ch, nm, nb, ctx, wvc}) c.writeFile(out);
    }
}
