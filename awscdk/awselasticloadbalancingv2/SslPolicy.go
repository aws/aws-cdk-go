package awselasticloadbalancingv2


// Elastic Load Balancing provides the following security policies for Application Load Balancers.
//
// We recommend the Recommended policy for general use. You can
// use the ForwardSecrecy policy if you require Forward Secrecy
// (FS).
//
// You can use one of the TLS policies to meet compliance and security
// standards that require disabling certain TLS protocol versions, or to
// support legacy clients that require deprecated ciphers.
//
// Example:
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   vpc := ec2.NewVpc(this, jsii.String("Vpc"), &VpcProps{
//   	MaxAzs: jsii.Number(1),
//   })
//   loadBalancedFargateService := ecsPatterns.NewApplicationMultipleTargetGroupsFargateService(this, jsii.String("myService"), &ApplicationMultipleTargetGroupsFargateServiceProps{
//   	Cluster: ecs.NewCluster(this, jsii.String("EcsCluster"), &ClusterProps{
//   		Vpc: *Vpc,
//   	}),
//   	MemoryLimitMiB: jsii.Number(256),
//   	TaskImageOptions: &ApplicationLoadBalancedTaskImageProps{
//   		Image: ecs.ContainerImage_FromRegistry(jsii.String("amazon/amazon-ecs-sample")),
//   	},
//   	EnableExecuteCommand: jsii.Boolean(true),
//   	LoadBalancers: &[]ApplicationLoadBalancerProps{
//   		&ApplicationLoadBalancerProps{
//   			Name: jsii.String("lb"),
//   			IdleTimeout: awscdk.Duration_Seconds(jsii.Number(400)),
//   			DomainName: jsii.String("api.example.com"),
//   			DomainZone: awscdk.NewPublicHostedZone(this, jsii.String("HostedZone"), &PublicHostedZoneProps{
//   				ZoneName: jsii.String("example.com"),
//   			}),
//   			Listeners: &[]ApplicationListenerProps{
//   				&ApplicationListenerProps{
//   					Name: jsii.String("listener"),
//   					Protocol: awscdk.ApplicationProtocol_HTTPS,
//   					Certificate: awscdk.Certificate_FromCertificateArn(this, jsii.String("Cert"), jsii.String("helloworld")),
//   					SslPolicy: awscdk.SslPolicy_TLS12_EXT,
//   				},
//   			},
//   		},
//   		&ApplicationLoadBalancerProps{
//   			Name: jsii.String("lb2"),
//   			IdleTimeout: awscdk.Duration_*Seconds(jsii.Number(120)),
//   			DomainName: jsii.String("frontend.com"),
//   			DomainZone: awscdk.NewPublicHostedZone(this, jsii.String("HostedZone"), &PublicHostedZoneProps{
//   				ZoneName: jsii.String("frontend.com"),
//   			}),
//   			Listeners: &[]ApplicationListenerProps{
//   				&ApplicationListenerProps{
//   					Name: jsii.String("listener2"),
//   					Protocol: awscdk.ApplicationProtocol_HTTPS,
//   					Certificate: awscdk.Certificate_*FromCertificateArn(this, jsii.String("Cert2"), jsii.String("helloworld")),
//   					SslPolicy: awscdk.SslPolicy_TLS12_EXT,
//   				},
//   			},
//   		},
//   	},
//   	TargetGroups: &[]ApplicationTargetProps{
//   		&ApplicationTargetProps{
//   			ContainerPort: jsii.Number(80),
//   			Listener: jsii.String("listener"),
//   		},
//   		&ApplicationTargetProps{
//   			ContainerPort: jsii.Number(90),
//   			PathPattern: jsii.String("a/b/c"),
//   			Priority: jsii.Number(10),
//   			Listener: jsii.String("listener"),
//   		},
//   		&ApplicationTargetProps{
//   			ContainerPort: jsii.Number(443),
//   			Listener: jsii.String("listener2"),
//   		},
//   		&ApplicationTargetProps{
//   			ContainerPort: jsii.Number(80),
//   			PathPattern: jsii.String("a/b/c"),
//   			Priority: jsii.Number(10),
//   			Listener: jsii.String("listener2"),
//   		},
//   	},
//   })
//
// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/create-https-listener.html
//
type SslPolicy string

const (
	// The recommended security policy for TLS listeners. This is the default policy for listeners created using the AWS Management Console.
	//
	// This policy includes TLS 1.3, and is backwards compatible with TLS 1.2
	//
	// When feature flag `@aws-cdk/aws-elasticloadbalancingv2:usePostQuantumTlsPolicy` is enabled,
	// listeners automatically use the post-quantum policy instead.
	SslPolicy_RECOMMENDED_TLS SslPolicy = "RECOMMENDED_TLS"
	// TLS 1.3 and 1.2 with post-quantum hybrid key exchange using ML-KEM.
	//
	// This uses the non-restricted variant (without -Res-) to maintain AES-CBC cipher support
	// for TLS 1.2 clients, ensuring backward compatibility.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html
	//
	SslPolicy_TLS13_12_PQ SslPolicy = "TLS13_12_PQ"
	// The recommended policy for http listeners.
	//
	// This is the default security policy for listeners created using the AWS CLI.
	SslPolicy_RECOMMENDED SslPolicy = "RECOMMENDED"
	// TLS1.2 and 1.3.
	SslPolicy_TLS13_RES SslPolicy = "TLS13_RES"
	// TLS1.2 and 1.3 and no SHA ciphers.
	SslPolicy_TLS13_EXT1 SslPolicy = "TLS13_EXT1"
	// TLS1.2 and 1.3 with all ciphers.
	SslPolicy_TLS13_EXT2 SslPolicy = "TLS13_EXT2"
	// TLS1.0 through 1.3 with all ciphers.
	SslPolicy_TLS13_10 SslPolicy = "TLS13_10"
	// TLS1.1 through 1.3 with all ciphers.
	SslPolicy_TLS13_11 SslPolicy = "TLS13_11"
	// TLS1.3 only.
	SslPolicy_TLS13_13 SslPolicy = "TLS13_13"
	// TLS 1.3 only with post-quantum hybrid key exchange using ML-KEM.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html
	//
	SslPolicy_TLS13_13_PQ SslPolicy = "TLS13_13_PQ"
	// TLS 1.2 and 1.3 with post-quantum hybrid key exchange using ML-KEM.
	//
	// Restricted cipher suite for enhanced security with quantum resistance.
	// Removes AES-CBC algorithms. AWS Console default policy for post-quantum cryptography.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html
	//
	SslPolicy_TLS13_12_RES_PQ SslPolicy = "TLS13_12_RES_PQ"
	// TLS 1.2 and 1.3 with post-quantum hybrid key exchange using ML-KEM.
	//
	// Extended cipher suite 1 with quantum resistance.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html
	//
	SslPolicy_TLS13_12_EXT1_PQ SslPolicy = "TLS13_12_EXT1_PQ"
	// TLS 1.2 and 1.3 with post-quantum hybrid key exchange using ML-KEM.
	//
	// Extended cipher suite 2 with quantum resistance.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html
	//
	SslPolicy_TLS13_12_EXT2_PQ SslPolicy = "TLS13_12_EXT2_PQ"
	// TLS 1.0 through 1.3 with post-quantum hybrid key exchange using ML-KEM.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html
	//
	SslPolicy_TLS13_10_PQ SslPolicy = "TLS13_10_PQ"
	// TLS 1.3 only with AES 128 and 256 GCM SHA ciphers.
	SslPolicy_FIPS_TLS13_13 SslPolicy = "FIPS_TLS13_13"
	// TLS 1.2 and 1.3 with AES and ECDHE GCM/SHA ciphers.
	SslPolicy_FIPS_TLS13_12_RES SslPolicy = "FIPS_TLS13_12_RES"
	// TLS 1.2 and 1.3 with ECDHE SHA/GCM ciphers, excluding SHA1 ciphers.
	SslPolicy_FIPS_TLS13_12 SslPolicy = "FIPS_TLS13_12"
	// TLS 1.2 and 1.3 with all ECDHE ciphers.
	SslPolicy_FIPS_TLS13_12_EXT0 SslPolicy = "FIPS_TLS13_12_EXT0"
	// TLS 1.2 and 1.3 with all AES and ECDHE ciphers excluding SHA1 ciphers.
	SslPolicy_FIPS_TLS13_12_EXT1 SslPolicy = "FIPS_TLS13_12_EXT1"
	// TLS 1.2 and 1.3 with all ciphers.
	SslPolicy_FIPS_TLS13_12_EXT2 SslPolicy = "FIPS_TLS13_12_EXT2"
	// TLS1.1 through 1.3 with all ciphers.
	SslPolicy_FIPS_TLS13_11 SslPolicy = "FIPS_TLS13_11"
	// TLS1.0 through 1.3 with all ciphers.
	SslPolicy_FIPS_TLS13_10 SslPolicy = "FIPS_TLS13_10"
	// TLS 1.3 only with post-quantum hybrid key exchange using ML-KEM.
	//
	// FIPS-compliant with quantum resistance.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#fips-security-policies
	//
	SslPolicy_FIPS_TLS13_13_PQ SslPolicy = "FIPS_TLS13_13_PQ"
	// TLS 1.2 and 1.3 with post-quantum hybrid key exchange using ML-KEM.
	//
	// FIPS-compliant with quantum resistance.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#fips-security-policies
	//
	SslPolicy_FIPS_TLS13_12_PQ SslPolicy = "FIPS_TLS13_12_PQ"
	// TLS 1.2 and 1.3 with post-quantum hybrid key exchange using ML-KEM.
	//
	// Restricted cipher suite for enhanced security with quantum resistance.
	// FIPS-compliant. AWS recommended policy for post-quantum cryptography with FIPS.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#fips-security-policies
	//
	SslPolicy_FIPS_TLS13_12_RES_PQ SslPolicy = "FIPS_TLS13_12_RES_PQ"
	// TLS 1.2 and 1.3 with post-quantum hybrid key exchange using ML-KEM.
	//
	// Extended cipher suite 0 with quantum resistance. FIPS-compliant.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#fips-security-policies
	//
	SslPolicy_FIPS_TLS13_12_EXT0_PQ SslPolicy = "FIPS_TLS13_12_EXT0_PQ"
	// TLS 1.2 and 1.3 with post-quantum hybrid key exchange using ML-KEM.
	//
	// Extended cipher suite 1 with quantum resistance. FIPS-compliant.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#fips-security-policies
	//
	SslPolicy_FIPS_TLS13_12_EXT1_PQ SslPolicy = "FIPS_TLS13_12_EXT1_PQ"
	// TLS 1.2 and 1.3 with post-quantum hybrid key exchange using ML-KEM.
	//
	// Extended cipher suite 2 with quantum resistance. FIPS-compliant.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#fips-security-policies
	//
	SslPolicy_FIPS_TLS13_12_EXT2_PQ SslPolicy = "FIPS_TLS13_12_EXT2_PQ"
	// TLS 1.0 through 1.3 with post-quantum hybrid key exchange using ML-KEM.
	//
	// FIPS-compliant with quantum resistance.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#fips-security-policies
	//
	SslPolicy_FIPS_TLS13_10_PQ SslPolicy = "FIPS_TLS13_10_PQ"
	// TLS 1.3 only, RFC 9151 (CNSA 1.0) strict policy. FIPS-compliant.
	//
	// Supports the single cipher TLS_AES_256_GCM_SHA384. Use a strict policy only when all
	// clients can negotiate RFC 9151 algorithms.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#rfc9151-security-policies
	//
	SslPolicy_RFC9151_TLS13_13 SslPolicy = "RFC9151_TLS13_13"
	// TLS 1.2 and 1.3, RFC 9151 (CNSA 1.0) strict policy. FIPS-compliant.
	//
	// Adds the ECDHE-ECDSA and ECDHE-RSA AES256-GCM-SHA384 ciphers on top of
	// {@link RFC9151_TLS13_13} for TLS 1.2 clients. Use a strict policy only when all clients
	// can negotiate RFC 9151 algorithms.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#rfc9151-security-policies
	//
	SslPolicy_RFC9151_TLS13_12 SslPolicy = "RFC9151_TLS13_12"
	// TLS 1.2 and 1.3, RFC 9151 (CNSA 1.0) strict policy. FIPS-compliant.
	//
	// Same as {@link RFC9151_TLS13_12} plus the non-ECDHE AES256-GCM-SHA384 cipher (extended
	// cipher suite 0). Use a strict policy only when all clients can negotiate RFC 9151 algorithms.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#rfc9151-security-policies
	//
	SslPolicy_RFC9151_TLS13_12_EXT0 SslPolicy = "RFC9151_TLS13_12_EXT0"
	// TLS 1.2 and 1.3, RFC 9151 (CNSA 1.0) interoperability policy. FIPS-compliant.
	//
	// Interop policies mix RFC 9151 and non-RFC 9151 ciphers so clients can transition gradually.
	// This variant adds the AES128-GCM-SHA256 ciphers (TLS_AES_128_GCM_SHA256,
	// ECDHE-ECDSA-AES128-GCM-SHA256, ECDHE-RSA-AES128-GCM-SHA256) to the RFC 9151 GCM ciphers.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#rfc9151-security-policies
	//
	SslPolicy_RFC9151_TLS13_12_INTEROP1 SslPolicy = "RFC9151_TLS13_12_INTEROP1"
	// TLS 1.2 and 1.3, RFC 9151 (CNSA 1.0) interoperability policy. FIPS-compliant.
	//
	// Extends {@link RFC9151_TLS13_12_INTEROP1} with the AES-SHA256 CBC ciphers
	// (ECDHE-ECDSA/RSA-AES256-SHA384 and ECDHE-ECDSA/RSA-AES128-SHA256).
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#rfc9151-security-policies
	//
	SslPolicy_RFC9151_TLS13_12_INTEROP2 SslPolicy = "RFC9151_TLS13_12_INTEROP2"
	// TLS 1.2 and 1.3, RFC 9151 (CNSA 1.0) interoperability policy. FIPS-compliant.
	//
	// Adds the AES-SHA1 CBC ciphers (ECDHE-ECDSA/RSA-AES256-SHA and ECDHE-ECDSA/RSA-AES128-SHA)
	// on top of the GCM and SHA256 ciphers, for the widest client compatibility of the interop
	// policies.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#rfc9151-security-policies
	//
	SslPolicy_RFC9151_TLS13_12_INTEROP3 SslPolicy = "RFC9151_TLS13_12_INTEROP3"
	// TLS 1.2 and 1.3, RFC 9151 (CNSA 1.0) interoperability policy. FIPS-compliant.
	//
	// AWS recommends starting with this policy: it supports clients that negotiate classical
	// TLS 1.3, TLS 1.2, or strict RFC 9151 algorithms, then move to a stricter policy as clients
	// gain RFC 9151 support. Also used for backend connections when any listener uses an RFC 9151 policy.
	// See: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/describe-ssl-policies.html#rfc9151-security-policies
	//
	SslPolicy_RFC9151_TLS13_12_INTEROP4 SslPolicy = "RFC9151_TLS13_12_INTEROP4"
	// Strong foward secrecy ciphers and TLV1.2 only (2020 edition). Same as FORWARD_SECRECY_TLS12_RES, but only supports GCM versions of the TLS ciphers.
	SslPolicy_FORWARD_SECRECY_TLS12_RES_GCM SslPolicy = "FORWARD_SECRECY_TLS12_RES_GCM"
	// Strong forward secrecy ciphers and TLS1.2 only.
	SslPolicy_FORWARD_SECRECY_TLS12_RES SslPolicy = "FORWARD_SECRECY_TLS12_RES"
	// Forward secrecy ciphers and TLS1.2 only.
	SslPolicy_FORWARD_SECRECY_TLS12 SslPolicy = "FORWARD_SECRECY_TLS12"
	// Forward secrecy ciphers only with TLS1.1 and 1.2.
	SslPolicy_FORWARD_SECRECY_TLS11 SslPolicy = "FORWARD_SECRECY_TLS11"
	// Forward secrecy ciphers only.
	SslPolicy_FORWARD_SECRECY SslPolicy = "FORWARD_SECRECY"
	// TLS1.2 only and no SHA ciphers.
	SslPolicy_TLS12 SslPolicy = "TLS12"
	// TLS1.2 only with all ciphers.
	SslPolicy_TLS12_EXT SslPolicy = "TLS12_EXT"
	// TLS1.1 and 1.2 with all ciphers.
	SslPolicy_TLS11 SslPolicy = "TLS11"
	// Support for DES-CBC3-SHA.
	//
	// Do not use this security policy unless you must support a legacy client
	// that requires the DES-CBC3-SHA cipher, which is a weak cipher.
	SslPolicy_LEGACY SslPolicy = "LEGACY"
)

