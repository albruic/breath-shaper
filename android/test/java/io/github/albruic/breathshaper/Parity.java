package io.github.albruic.breathshaper;

import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.InputStreamReader;

/** The Java side of the comparison: see test/parity/main.go. */
public class Parity {
    public static void main(String[] a) throws Exception {
        final StringBuilder out = new StringBuilder();
        Engine.Processor p = new Engine.Processor(new Engine.Settings());
        p.setOutput(new Engine.Out() {
            @Override
            public void send(byte[] msg) {
                for (byte b : msg) out.append(String.format("%02x", b & 0xFF));
                out.append('\n');
            }
        });
        BufferedReader in = new BufferedReader(new InputStreamReader(System.in));
        for (String l = in.readLine(); l != null; l = in.readLine()) {
            String arg = l.substring(2);
            if (l.charAt(0) == 'S') {
                synchronized (p) {
                    Hub.apply(p.s, new JSONObject(arg));
                    p.settingsChanged();
                }
            } else if (l.charAt(0) == 'M') {
                String[] h = arg.split(" ");
                byte[] m = new byte[h.length];
                for (int i = 0; i < m.length; i++) m[i] = (byte) Integer.parseInt(h[i], 16);
                p.handle(m);
            } else {
                p.step(Double.parseDouble(arg));
            }
            Engine.Monitor m = p.monitor();
            out.append("= " + m.breathIn + " " + m.breathOut + " " + m.velIn + " " + m.velOut + " " + m.notes + " "
                    + java.util.Arrays.toString(m.other).replace(",", "") + " " + java.util.Arrays.toString(m.note).replace(",", "")
                    + " " + p.s.keep_from + " " + p.s.keep_to + " " + p.s.block_cc + "\n");
        }
        System.out.print(out);
    }
}
