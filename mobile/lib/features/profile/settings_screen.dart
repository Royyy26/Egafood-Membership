// M-25 Pengaturan, bagian "Pemberitahuan di HP" saja (hi-fi design/hifi-profil.html, dokumen 41 §1, RN-1/RN-2).
// Setiap sakelar langsung disimpan (PUT /notifications/preferences dengan ketiga nilai). Bila gagal, sakelar kembali
// ke nilai sebelumnya. Keamanan dan akun ada di layar terpisah (account_screens.dart, dokumen 46).
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/api/api_error.dart';
import '../../core/api/generated/models.g.dart';
import '../../core/session.dart';
import '../../design/theme.dart';
import '../../design/widgets.dart';

class SettingsScreen extends ConsumerStatefulWidget {
  const SettingsScreen({super.key});
  @override
  ConsumerState<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends ConsumerState<SettingsScreen> {
  NotificationPreferences? _p;
  ApiException? _error;
  bool _saving = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final r = await ref.read(memberApiProvider).getNotificationPreferences();
      if (mounted) setState(() => _p = r.data);
    } catch (e) {
      if (mounted) setState(() => _error = ApiException.from(e));
    }
  }

  Future<void> _set(NotificationPreferences next) async {
    final prev = _p;
    setState(() {
      _p = next;
      _saving = true;
    });
    try {
      final r = await ref.read(memberApiProvider).setNotificationPreferences(next);
      if (mounted) setState(() => _p = r.data);
    } catch (e) {
      if (!mounted) return;
      setState(() => _p = prev);
      final x = ApiException.from(e);
      showEgSnack(context, x.userMessage, error: true, icon: x.isNetwork ? 'i-wifi-off' : 'i-alert');
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = _p;
    final top = EgTopBar(title: 'Pengaturan', onBack: () => context.canPop() ? context.pop() : context.go('/profil'));
    if (p == null) {
      return EgPage(top: top, children: [
        _error == null
            ? const LoadingBody()
            : Padding(padding: const EdgeInsets.only(top: EgSpace.s6), child: ErrorBody(message: _error!.userMessage, onRetry: _load)),
      ]);
    }
    NotificationPreferences w({bool? pt, bool? rd, bool? pi}) => NotificationPreferences(
          pointsTransactions: pt ?? p.pointsTransactions,
          redemption: rd ?? p.redemption,
          programInfo: pi ?? p.programInfo,
        );
    return EgPage(top: top, children: [
      Padding(
        padding: const EdgeInsets.fromLTRB(EgSpace.s1, EgSpace.s2, 0, EgSpace.s2),
        child: Semantics(header: true, child: Text('Pemberitahuan di HP', style: EgText.over)),
      ),
      Surface(
        child: Column(children: [
          _Toggle(
            title: 'Poin dan transaksi',
            sub: 'Poin masuk, siap ditukar, dikoreksi, akan kedaluwarsa',
            value: p.pointsTransactions,
            onChanged: _saving ? null : (v) => _set(w(pt: v)),
          ),
          const Divider(height: 1, indent: EgSpace.s4, color: EgColors.line),
          _Toggle(
            title: 'Penukaran',
            sub: 'Disetujui, dikirim, ditolak',
            value: p.redemption,
            onChanged: _saving ? null : (v) => _set(w(rd: v)),
          ),
          const Divider(height: 1, indent: EgSpace.s4, color: EgColors.line),
          _Toggle(
            title: 'Promo dan info program',
            sub: 'Program poin dan penawaran',
            value: p.programInfo,
            onChanged: _saving ? null : (v) => _set(w(pi: v)),
          ),
        ]),
      ),
      Padding(
        padding: const EdgeInsets.fromLTRB(EgSpace.s1, EgSpace.s3, EgSpace.s1, 0),
        child: Text('Semua kabar tetap tersimpan di tab Notifikasi. Pengaturan ini hanya untuk bunyi dan pemberitahuan di HP.',
            style: EgText.cap),
      ),
    ]);
  }
}

/// .li + .track — baris dengan sakelar; seluruh baris bisa ditekan.
class _Toggle extends StatelessWidget {
  const _Toggle({required this.title, required this.sub, required this.value, required this.onChanged});
  final String title;
  final String sub;
  final bool value;
  final ValueChanged<bool>? onChanged;
  @override
  Widget build(BuildContext context) => MergeSemantics(
        child: InkWell(
          onTap: onChanged == null ? null : () => onChanged!(!value),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(EgSpace.s4, EgSpace.s3, EgSpace.s3, EgSpace.s3),
            child: Row(children: [
              Expanded(
                child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                  Text(title, style: inter(600, 14, 20, color: EgColors.text)),
                  Text(sub, style: inter(400, 13, 18, color: EgColors.text2)),
                ]),
              ),
              const SizedBox(width: EgSpace.s3),
              Switch(
                value: value,
                onChanged: onChanged,
                activeThumbColor: Colors.white,
                activeTrackColor: EgColors.primary,
                inactiveThumbColor: EgColors.text2,
                inactiveTrackColor: EgColors.bg,
                trackOutlineColor: WidgetStateProperty.resolveWith((s) => s.contains(WidgetState.selected) ? EgColors.primary : EgColors.text2),
              ),
            ]),
          ),
        ),
      );
}
