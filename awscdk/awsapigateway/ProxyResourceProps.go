package awsapigateway


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var authorizer Authorizer
//   var integration Integration
//   var model Model
//   var requestValidator RequestValidator
//   var resource Resource
//
//   proxyResourceProps := &ProxyResourceProps{
//   	Parent: resource,
//
//   	// the properties below are optional
//   	AnyMethod: jsii.Boolean(false),
//   	AutoConfigurePathParameter: jsii.Boolean(false),
//   	DefaultCorsPreflightOptions: &CorsOptions{
//   		AllowOrigins: &[]*string{
//   			jsii.String("allowOrigins"),
//   		},
//
//   		// the properties below are optional
//   		AllowCredentials: jsii.Boolean(false),
//   		AllowHeaders: &[]*string{
//   			jsii.String("allowHeaders"),
//   		},
//   		AllowMethods: &[]*string{
//   			jsii.String("allowMethods"),
//   		},
//   		DisableCache: jsii.Boolean(false),
//   		ExposeHeaders: &[]*string{
//   			jsii.String("exposeHeaders"),
//   		},
//   		MaxAge: cdk.Duration_Minutes(jsii.Number(30)),
//   		StatusCode: jsii.Number(123),
//   	},
//   	DefaultIntegration: integration,
//   	DefaultMethodOptions: &MethodOptions{
//   		ApiKeyRequired: jsii.Boolean(false),
//   		AuthorizationScopes: &[]*string{
//   			jsii.String("authorizationScopes"),
//   		},
//   		AuthorizationType: awscdk.Aws_apigateway.AuthorizationType_NONE,
//   		Authorizer: authorizer,
//   		MethodResponses: &[]MethodResponse{
//   			&MethodResponse{
//   				StatusCode: jsii.String("statusCode"),
//
//   				// the properties below are optional
//   				ResponseModels: map[string]IModel{
//   					"responseModelsKey": model,
//   				},
//   				ResponseParameters: map[string]*bool{
//   					"responseParametersKey": jsii.Boolean(false),
//   				},
//   			},
//   		},
//   		OperationName: jsii.String("operationName"),
//   		RequestModels: map[string]IModel{
//   			"requestModelsKey": model,
//   		},
//   		RequestParameters: map[string]*bool{
//   			"requestParametersKey": jsii.Boolean(false),
//   		},
//   		RequestValidator: requestValidator,
//   		RequestValidatorOptions: &RequestValidatorOptions{
//   			RequestValidatorName: jsii.String("requestValidatorName"),
//   			ValidateRequestBody: jsii.Boolean(false),
//   			ValidateRequestParameters: jsii.Boolean(false),
//   		},
//   	},
//   }
//
type ProxyResourceProps struct {
	// Adds a CORS preflight OPTIONS method to this resource and all child resources.
	//
	// You can add CORS at the resource-level using `addCorsPreflight`.
	// Default: - CORS is disabled.
	//
	DefaultCorsPreflightOptions *CorsOptions `field:"optional" json:"defaultCorsPreflightOptions" yaml:"defaultCorsPreflightOptions"`
	// An integration to use as a default for all methods created within this API unless an integration is specified.
	// Default: - Inherited from parent.
	//
	DefaultIntegration Integration `field:"optional" json:"defaultIntegration" yaml:"defaultIntegration"`
	// Method options to use as a default for all methods created within this API unless custom options are specified.
	// Default: - Inherited from parent.
	//
	DefaultMethodOptions *MethodOptions `field:"optional" json:"defaultMethodOptions" yaml:"defaultMethodOptions"`
	// Adds an "ANY" method to this resource.
	//
	// If set to `false`, you will have to explicitly
	// add methods to this resource after it's created.
	// Default: true.
	//
	AnyMethod *bool `field:"optional" json:"anyMethod" yaml:"anyMethod"`
	// Automatically configure path parameter mapping for the proxy resource.
	//
	// When enabled, this property automatically configures both the method request
	// and integration request to properly handle the proxy path parameter:
	// - Adds `method.request.path.proxy: true` to method request parameters
	// - Adds `integration.request.path.proxy: 'method.request.path.proxy'` to integration request parameters
	//
	// This matches the behavior of the AWS Console when creating proxy resources
	// and eliminates the need to manually configure path parameters.
	//
	// This is meant for integrations whose URI uses `{proxy}`, such as HTTP
	// integrations. Lambda proxy (`AWS_PROXY`) integrations do not need it, as
	// Lambda already receives the full request path. The mapping is added even
	// when the integration URI has no `{proxy}`.
	//
	// Mock integrations are left unchanged. When the proxy is added to the root
	// resource, the method that is also added to the root has no `{proxy}` path
	// parameter, so it is not configured.
	// Default: false.
	//
	AutoConfigurePathParameter *bool `field:"optional" json:"autoConfigurePathParameter" yaml:"autoConfigurePathParameter"`
	// The parent resource of this resource.
	//
	// You can either pass another
	// `Resource` object or the root resource of a `RestApi` (`api.root`) here.
	Parent IResource `field:"required" json:"parent" yaml:"parent"`
}

