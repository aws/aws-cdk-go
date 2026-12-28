package awsresiliencehubv2


// Configuration for automatic report generation on a Service.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_resiliencehubv2 as resiliencehubv2 } from '@aws-cdk/cfn-property-mixins';
//   const serviceReportConfigurationProperty: resiliencehubv2.CfnServicePropsMixin.ServiceReportConfigurationProperty = {
//     reportOutput: [{
//       s3: {
//         bucketOwner: 'bucketOwner',
//         bucketPath: 'bucketPath',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-servicereportconfiguration.html
//
type CfnServicePropsMixin_ServiceReportConfigurationProperty struct {
	// Output destinations for generated reports.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resiliencehubv2-service-servicereportconfiguration.html#cfn-resiliencehubv2-service-servicereportconfiguration-reportoutput
	//
	ReportOutput interface{} `field:"optional" json:"reportOutput" yaml:"reportOutput"`
}

