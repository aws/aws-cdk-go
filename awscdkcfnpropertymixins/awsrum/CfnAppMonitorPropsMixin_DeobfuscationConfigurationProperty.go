package awsrum


// A structure that contains the configuration for how an app monitor can deobfuscate stack traces.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rum as rum } from '@aws-cdk/cfn-property-mixins';
//   const deobfuscationConfigurationProperty: rum.CfnAppMonitorPropsMixin.DeobfuscationConfigurationProperty = {
//     javaScriptSourceMaps: {
//       s3Uri: 's3Uri',
//       status: 'status',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rum-appmonitor-deobfuscationconfiguration.html
//
type CfnAppMonitorPropsMixin_DeobfuscationConfigurationProperty struct {
	// A structure that contains the configuration for how an app monitor can unminify JavaScript error stack traces using source maps.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rum-appmonitor-deobfuscationconfiguration.html#cfn-rum-appmonitor-deobfuscationconfiguration-javascriptsourcemaps
	//
	JavaScriptSourceMaps interface{} `field:"optional" json:"javaScriptSourceMaps" yaml:"javaScriptSourceMaps"`
}

