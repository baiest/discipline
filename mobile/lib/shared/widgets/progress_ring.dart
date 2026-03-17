import 'package:flutter/material.dart';

class ProgressRing extends StatelessWidget {
  final double percent;
  final Color trackColor;
  final Color fillColor;
  final double strokeWidth;
  final double? size;

  const ProgressRing({
    super.key,
    required this.percent,
    required this.trackColor,
    required this.fillColor,
    this.strokeWidth = 8,
    this.size,
  });

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final diameter =
            size ?? (constraints.maxWidth > 0 ? constraints.maxWidth * 0.45 : 160);
        final constrainedSize = constraints.maxWidth > 0
            ? (diameter > constraints.maxWidth ? constraints.maxWidth : diameter)
            : diameter;

        return SizedBox(
          width: constrainedSize,
          height: constrainedSize,
          child: CustomPaint(
            painter: _ProgressRingPainter(
              percent: percent,
              trackColor: trackColor,
              fillColor: fillColor,
              strokeWidth: strokeWidth,
            ),
          ),
        );
      },
    );
  }
}

class _ProgressRingPainter extends CustomPainter {
  final double percent;
  final Color trackColor;
  final Color fillColor;
  final double strokeWidth;

  _ProgressRingPainter({
    required this.percent,
    required this.trackColor,
    required this.fillColor,
    required this.strokeWidth,
  });

  @override
  void paint(Canvas canvas, Size size) {
    final center = Offset(size.width / 2, size.height / 2);
    final radius = (size.width - strokeWidth) / 2;

    // Draw track
    canvas.drawCircle(
      center,
      radius,
      Paint()
        ..color = trackColor
        ..style = PaintingStyle.stroke
        ..strokeWidth = strokeWidth
        ..strokeCap = StrokeCap.round,
    );

    // Draw fill
    canvas.drawArc(
      Rect.fromCircle(center: center, radius: radius),
      -90 * (3.14159265359 / 180), // Start at top (-90 degrees)
      percent * 360 * (3.14159265359 / 180), // Sweep angle
      false,
      Paint()
        ..color = fillColor
        ..style = PaintingStyle.stroke
        ..strokeWidth = strokeWidth
        ..strokeCap = StrokeCap.round,
    );
  }

  @override
  bool shouldRepaint(_ProgressRingPainter oldDelegate) {
    return oldDelegate.percent != percent ||
        oldDelegate.trackColor != trackColor ||
        oldDelegate.fillColor != fillColor;
  }
}
