declare namespace Api {

    namespace Auth {

        interface Api {
            post: {
                /** 用户登录 */
                login: (params: NetParams.AuthUserLogin) => Promise<NetReq.AuthUserLogin>;
                /** 用户注册 */
                register: (params: NetParams.AuthUserRegister) => Promise<NetReq.AuthUserRegister>;
            };
        }
        
        namespace NetParams {
            interface AuthUserLogin {
                /** 用户名 */
                username: string;
                /** 密码 */
                password: string;
                captcha_verify_param?: string;
            }

            interface AuthUserRegister extends AuthUserLogin {

            }
        }

        namespace NetReq {
            interface AuthUserLogin {
                token?: string;
                two_factor_ticket?: string;
            }

            interface AuthUserRegister {
                /** 用户UID */
                id: number;
                token?: string;
                /** 用户名 */
                username: string;
            }
        }

    }

}