import { INestApplication, ValidationPipe } from '@nestjs/common';
import { Test, TestingModule } from '@nestjs/testing';
import { JwtService } from '@nestjs/jwt';
import request from 'supertest';
import { AppModule } from '../src/app.module';

describe('StatisticsController (e2e)', () => {
  let app: INestApplication;
  let token: string;

  beforeAll(async () => {
    process.env.JWT_SECRET = 'test-secret';

    const moduleFixture: TestingModule = await Test.createTestingModule({
      imports: [AppModule],
    }).compile();

    app = moduleFixture.createNestApplication();
    app.useGlobalPipes(new ValidationPipe({ whitelist: true, transform: true }));
    await app.init();

    const jwtService = new JwtService({ secret: 'test-secret' });
    token = await jwtService.signAsync({ sub: 'e2e-test' });
  });

  afterAll(async () => {
    await app.close();
  });

  it('rejects requests without a token', () => {
    return request(app.getHttpServer())
      .post('/api/v1/statistics')
      .send({ matrices: { a: [[1, 2], [3, 4]] } })
      .expect(401);
  });

  it('computes statistics for authenticated requests', () => {
    return request(app.getHttpServer())
      .post('/api/v1/statistics')
      .set('Authorization', `Bearer ${token}`)
      .send({
        matrices: {
          q: [
            [1, 0],
            [0, 1],
          ],
          r: [
            [2, 3],
            [0, 4],
          ],
        },
      })
      .expect(200)
      .then((response: request.Response) => {
        expect(response.body.max).toBe(4);
        expect(response.body.min).toBe(0);
        expect(response.body.sum).toBe(11);
        expect(response.body.anyDiagonal).toBe(true);
      });
  });
});
