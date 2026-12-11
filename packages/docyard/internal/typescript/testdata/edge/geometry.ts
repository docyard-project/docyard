declare function sealed(target: Function): void;

/** A drawable shape. */
export interface Shape {
  /** Area of the shape. */
  area(): number;
  /** Optional label. */
  label?: string;
  readonly [key: string]: unknown;
}

/**
 * A circle.
 *
 * @typeParam U - Unit of the radius.
 */
@sealed
export class Circle<U extends string = "m"> implements Shape {
  /**
   * @param radius - The radius.
   * @param id - Identifier; defaults to 1.
   */
  constructor(
    public readonly radius: number,
    protected id = 1,
  ) {}

  /** The diameter; can be set. */
  get diameter(): number {
    return this.radius * 2;
  }
  set diameter(value: number) {}

  /** The unit label (read only). */
  get unit(): U {
    return "m" as U;
  }

  /** Area of the circle. */
  area(): number {
    return Math.PI * this.radius ** 2;
  }

  /**
   * Scale by a factor.
   *
   * @param factor - The factor.
   */
  scale(factor: number): Circle<U>;
  /**
   * Scale by separate factors; the second is ignored for circles.
   *
   * @param x - Horizontal factor.
   * @param y - Vertical factor.
   */
  scale(x: number, y: number): Circle<U>;
  scale(x: number, _y?: number): Circle<U> {
    return this;
  }

  /** Iterate over the points. */
  *[Symbol.iterator](): Generator<number> {
    yield 1;
  }

  #hidden = 1;
  private secret = 2;
  _internalByConvention = 3;
}

/** Calls and constructs. */
export interface Callable {
  /** Call it. */
  (value: string): number;
  /** Construct it. */
  new (value: string): Callable;
}

/** The area of any shape. */
export function area(shape: Shape): number {
  return shape.area();
}
