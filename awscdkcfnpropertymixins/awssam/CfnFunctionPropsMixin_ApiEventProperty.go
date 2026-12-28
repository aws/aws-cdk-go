package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//
//   declare const customStatements: any;
//   const apiEventProperty: sam.CfnFunctionPropsMixin.ApiEventProperty = {
//     auth: {
//       apiKeyRequired: false,
//       authorizationScopes: ['authorizationScopes'],
//       authorizer: 'authorizer',
//       resourcePolicy: {
//         awsAccountBlacklist: ['awsAccountBlacklist'],
//         awsAccountWhitelist: ['awsAccountWhitelist'],
//         customStatements: [customStatements],
//         intrinsicVpcBlacklist: ['intrinsicVpcBlacklist'],
//         intrinsicVpceBlacklist: ['intrinsicVpceBlacklist'],
//         intrinsicVpceWhitelist: ['intrinsicVpceWhitelist'],
//         intrinsicVpcWhitelist: ['intrinsicVpcWhitelist'],
//         ipRangeBlacklist: ['ipRangeBlacklist'],
//         ipRangeWhitelist: ['ipRangeWhitelist'],
//         sourceVpcBlacklist: ['sourceVpcBlacklist'],
//         sourceVpcWhitelist: ['sourceVpcWhitelist'],
//       },
//     },
//     method: 'method',
//     path: 'path',
//     requestModel: {
//       model: 'model',
//       required: false,
//       validateBody: false,
//       validateParameters: false,
//     },
//     requestParameters: ['requestParameters'],
//     restApiId: 'restApiId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-apievent.html
//
type CfnFunctionPropsMixin_ApiEventProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-apievent.html#cfn-serverless-function-apievent-auth
	//
	Auth interface{} `field:"optional" json:"auth" yaml:"auth"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-apievent.html#cfn-serverless-function-apievent-method
	//
	Method *string `field:"optional" json:"method" yaml:"method"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-apievent.html#cfn-serverless-function-apievent-path
	//
	Path *string `field:"optional" json:"path" yaml:"path"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-apievent.html#cfn-serverless-function-apievent-requestmodel
	//
	RequestModel interface{} `field:"optional" json:"requestModel" yaml:"requestModel"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-apievent.html#cfn-serverless-function-apievent-requestparameters
	//
	RequestParameters interface{} `field:"optional" json:"requestParameters" yaml:"requestParameters"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-apievent.html#cfn-serverless-function-apievent-restapiid
	//
	RestApiId *string `field:"optional" json:"restApiId" yaml:"restApiId"`
}

