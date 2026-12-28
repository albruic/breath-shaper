package android.os;
import java.util.HashMap;
public class Bundle extends HashMap<String, Object> {
    public String getString(String k) { return (String) get(k); }
    @SuppressWarnings("unchecked") public <T> T getParcelable(String k) { return (T) get(k); }
}
