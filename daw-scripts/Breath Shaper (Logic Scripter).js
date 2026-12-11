// Breath Shaper for Logic Pro - Scripter MIDI FX
// Same processing as the Breath Shaper app, inside Logic: no extra program, no virtual port.
// Install: on the software instrument track, MIDI FX slot > Scripter > Open Script in Editor,
// replace everything with this file, click "Run Script", then save the Scripter preset.
// Smoothing is not available in this version.

var PluginParameters = [
  { name: "Breath CC in", type: "lin", minValue: 0, maxValue: 127, numberOfSteps: 127, defaultValue: 2 },
  { name: "Breath CC out", type: "lin", minValue: 0, maxValue: 127, numberOfSteps: 127, defaultValue: 2 },
  { name: "Input min", type: "lin", minValue: 0, maxValue: 127, numberOfSteps: 127, defaultValue: 0 },
  { name: "Input max", type: "lin", minValue: 0, maxValue: 127, numberOfSteps: 127, defaultValue: 127 },
  { name: "Curve (<1 soft, >1 hard)", type: "lin", minValue: 0.2, maxValue: 4, numberOfSteps: 380, defaultValue: 1 },
  { name: "Output min", type: "lin", minValue: 0, maxValue: 127, numberOfSteps: 127, defaultValue: 0 },
  { name: "Output max", type: "lin", minValue: 0, maxValue: 127, numberOfSteps: 127, defaultValue: 127 },
  { name: "Also send CC11 (Expression)", type: "menu", valueStrings: ["Off", "On"], defaultValue: 0 },
  { name: "Also send CC7 (Volume)", type: "menu", valueStrings: ["Off", "On"], defaultValue: 0 },
  { name: "Also send Aftertouch", type: "menu", valueStrings: ["Off", "On"], defaultValue: 0 },
  { name: "Velocity mode", type: "menu",
    valueStrings: ["Controller velocity, reshaped", "Fixed velocity", "Velocity from breath"], defaultValue: 0 },
  { name: "Fixed value", type: "lin", minValue: 1, maxValue: 127, numberOfSteps: 126, defaultValue: 100 },
  { name: "Velocity min (base)", type: "lin", minValue: 1, maxValue: 127, numberOfSteps: 126, defaultValue: 1 },
  { name: "Velocity max", type: "lin", minValue: 1, maxValue: 127, numberOfSteps: 126, defaultValue: 127 },
  { name: "Velocity curve", type: "lin", minValue: 0.2, maxValue: 4, numberOfSteps: 380, defaultValue: 1 }
];

var rawBreath = 0;
var lastSent = {};

function P(name) { return GetParameter(name); }
function R(name) { return Math.round(GetParameter(name)); }

function shape(raw, inMin, inMax, curve, outMin, outMax) {
  var x;
  if (inMax <= inMin) {
    x = raw >= inMax ? 1 : 0;
  } else {
    x = (Math.min(Math.max(raw, inMin), inMax) - inMin) / (inMax - inMin);
  }
  return outMin + (outMax - outMin) * Math.pow(x, Math.max(0.05, curve));
}

function sendOnce(key, make) {
  var ev = make();
  var v = ev.value;
  if (lastSent[key] === v) return;
  lastSent[key] = v;
  ev.send();
}

function ParameterChanged(index, value) {
  lastSent = {}; // send again with the new settings
}

function HandleMIDI(event) {
  if (event instanceof ControlChange && event.number == R("Breath CC in")) {
    rawBreath = event.value;
    var v = Math.round(shape(rawBreath, R("Input min"), R("Input max"), P("Curve (<1 soft, >1 hard)"),
                             R("Output min"), R("Output max")));
    v = Math.min(Math.max(v, 0), 127);
    var ch = event.channel;
    var outs = [R("Breath CC out")];
    if (R("Also send CC11 (Expression)") == 1) outs.push(11);
    if (R("Also send CC7 (Volume)") == 1) outs.push(7);
    outs.forEach(function (num) {
      sendOnce("cc" + num + "/" + ch, function () {
        var cc = new ControlChange(event);
        cc.number = num;
        cc.value = v;
        return cc;
      });
    });
    if (R("Also send Aftertouch") == 1) {
      sendOnce("at/" + ch, function () {
        var at = new ChannelPressure();
        at.channel = ch;
        at.value = v;
        return at;
      });
    }
    return;
  }
  if (event instanceof NoteOn && event.velocity > 0) {
    var mode = R("Velocity mode");
    var vel;
    if (mode == 1) {
      vel = R("Fixed value");
    } else if (mode == 2) {
      vel = shape(rawBreath, R("Input min"), R("Input max"), P("Velocity curve"),
                  R("Velocity min (base)"), R("Velocity max"));
    } else {
      vel = shape(event.velocity, 1, 127, P("Velocity curve"), R("Velocity min (base)"), R("Velocity max"));
    }
    event.velocity = Math.min(Math.max(Math.round(vel), 1), 127);
    event.send();
    return;
  }
  event.send();
}
