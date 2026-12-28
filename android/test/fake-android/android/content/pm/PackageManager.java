package android.content.pm;
public class PackageManager {
    public static final int PERMISSION_GRANTED = 0;
    public static class NameNotFoundException extends Exception {}
    public static class PackageInfo { public String versionName = "test"; }
    public PackageInfo getPackageInfo(String n, int f) throws NameNotFoundException { return new PackageInfo(); }
}
