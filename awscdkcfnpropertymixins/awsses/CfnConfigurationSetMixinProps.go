package awsses

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnConfigurationSetPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const cfnConfigurationSetMixinProps: ses.CfnConfigurationSetMixinProps = {
//     archivingOptions: {
//       archiveArn: 'archiveArn',
//     },
//     deliveryOptions: {
//       maxDeliverySeconds: 123,
//       sendingPoolName: 'sendingPoolName',
//       tlsPolicy: 'tlsPolicy',
//     },
//     name: 'name',
//     reputationOptions: {
//       reputationMetricsEnabled: false,
//     },
//     sendingOptions: {
//       sendingEnabled: false,
//     },
//     suppressionOptions: {
//       suppressedReasons: ['suppressedReasons'],
//       validationOptions: {
//         conditionThreshold: {
//           conditionThresholdEnabled: 'conditionThresholdEnabled',
//           overallConfidenceThreshold: {
//             confidenceVerdictThreshold: 'confidenceVerdictThreshold',
//           },
//         },
//       },
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     trackingOptions: {
//       customRedirectDomain: 'customRedirectDomain',
//       httpsPolicy: 'httpsPolicy',
//     },
//     vdmOptions: {
//       dashboardOptions: {
//         engagementMetrics: 'engagementMetrics',
//       },
//       guardianOptions: {
//         optimizedSharedDelivery: 'optimizedSharedDelivery',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationset.html
//
type CfnConfigurationSetMixinProps struct {
	// An object that defines a MailManager archive that is used to preserve emails that you send using the configuration set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationset.html#cfn-ses-configurationset-archivingoptions
	//
	ArchivingOptions interface{} `field:"optional" json:"archivingOptions" yaml:"archivingOptions"`
	// Specifies the name of the dedicated IP pool to associate with the configuration set and whether messages that use the configuration set are required to use Transport Layer Security (TLS).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationset.html#cfn-ses-configurationset-deliveryoptions
	//
	DeliveryOptions interface{} `field:"optional" json:"deliveryOptions" yaml:"deliveryOptions"`
	// The name of the configuration set. The name must meet the following requirements:.
	//
	// - Contain only letters (a-z, A-Z), numbers (0-9), underscores (_), or dashes (-).
	// - Contain 64 characters or fewer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationset.html#cfn-ses-configurationset-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// An object that defines whether or not Amazon SES collects reputation metrics for the emails that you send that use the configuration set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationset.html#cfn-ses-configurationset-reputationoptions
	//
	ReputationOptions interface{} `field:"optional" json:"reputationOptions" yaml:"reputationOptions"`
	// An object that defines whether or not Amazon SES can send email that you send using the configuration set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationset.html#cfn-ses-configurationset-sendingoptions
	//
	SendingOptions interface{} `field:"optional" json:"sendingOptions" yaml:"sendingOptions"`
	// An object that contains information about the suppression list preferences for your account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationset.html#cfn-ses-configurationset-suppressionoptions
	//
	SuppressionOptions interface{} `field:"optional" json:"suppressionOptions" yaml:"suppressionOptions"`
	// An array of objects that define the tags (keys and values) that are associated with the configuration set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationset.html#cfn-ses-configurationset-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// An object that defines the open and click tracking options for emails that you send using the configuration set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationset.html#cfn-ses-configurationset-trackingoptions
	//
	TrackingOptions interface{} `field:"optional" json:"trackingOptions" yaml:"trackingOptions"`
	// The Virtual Deliverability Manager (VDM) options that apply to the configuration set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationset.html#cfn-ses-configurationset-vdmoptions
	//
	VdmOptions interface{} `field:"optional" json:"vdmOptions" yaml:"vdmOptions"`
}

