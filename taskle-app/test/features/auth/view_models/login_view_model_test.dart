import 'package:taskle_app/src/common/patterns/result_pattern.dart';
import 'package:taskle_app/src/common/patterns/state_pattern.dart';
import 'package:taskle_app/src/features/auth/exceptions/auth_exception.dart';
import 'package:taskle_app/src/features/auth/models/auth_model.dart';
import 'package:taskle_app/src/features/auth/models/user_model.dart';
import 'package:taskle_app/src/features/auth/view_models/login_view_model.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';

import 'package:taskle_app/src/common/services/connection_service.dart';
import 'package:taskle_app/src/common/services/http_service.dart';
import 'package:taskle_app/src/common/services/storage_service.dart';
import 'package:taskle_app/src/features/auth/repositories/auth_repository.dart';
import 'package:taskle_app/src/features/auth/view_models/auth_session_view_model.dart';
import 'package:taskle_app/src/features/auth/view_models/register_view_model.dart';

class MockConnectionService extends Mock implements ConnectionService {}
class MockHttpService extends Mock implements HttpService {}
class MockStorageService extends Mock implements StorageService {}
class MockAuthRepository extends Mock implements AuthRepository {}
class MockLoginViewModel extends Mock implements LoginViewModel {}
class MockRegisterViewModel extends Mock implements RegisterViewModel {}
class MockAuthSessionViewModel extends Mock implements AuthSessionViewModel {}



void main() {
  late MockAuthRepository mockRepository;
  late LoginViewModelImpl viewModel;

  final authModel = AuthModel(
    accessToken: 'token_123',
    refreshToken: 'refresh_123',
    user: UserModel(
      id: 1,
      name: 'Test',
      email: 'test@example.com',
      createdAt: DateTime.parse('2024-01-01T00:00:00Z'),
    ),
  );

  setUpAll(() {
    registerFallbackValue(
      ErrorResult(error: AuthException('dummy')),
    );
  });

  setUp(() {
    mockRepository = MockAuthRepository();
    viewModel = LoginViewModelImpl(authRepository: mockRepository);
  });

  tearDown(() => viewModel.dispose());

  test('initial state is InitialState', () {
    expect(viewModel.state, isA<InitialState>());
  });

  test('login success emits SuccessState', () async {
    when(
      () => mockRepository.login(
        email: any(named: 'email'),
        password: any(named: 'password'),
      ),
    ).thenAnswer((_) async => SuccessResult(value: authModel));

    await viewModel.login(email: 'test@example.com', password: 'password123');

    expect(viewModel.state, isA<SuccessState<AuthModel, AuthException>>());
  });

  test('login error emits ErrorState', () async {
    when(
      () => mockRepository.login(
        email: any(named: 'email'),
        password: any(named: 'password'),
      ),
    ).thenAnswer(
      (_) async => ErrorResult(error: AuthException('Invalid credentials')),
    );

    await viewModel.login(email: 'test@example.com', password: 'wrong');

    expect(viewModel.state, isA<ErrorState<AuthModel, AuthException>>());
  });
}
