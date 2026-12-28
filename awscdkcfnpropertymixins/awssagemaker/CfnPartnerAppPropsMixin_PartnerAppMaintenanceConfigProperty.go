package awssagemaker


// A collection of settings that specify the maintenance schedule for the PartnerApp.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const partnerAppMaintenanceConfigProperty: sagemaker.CfnPartnerAppPropsMixin.PartnerAppMaintenanceConfigProperty = {
//     maintenanceWindowStart: 'maintenanceWindowStart',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-partnerapp-partnerappmaintenanceconfig.html
//
type CfnPartnerAppPropsMixin_PartnerAppMaintenanceConfigProperty struct {
	// The maintenance window start day and time for the PartnerApp.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-partnerapp-partnerappmaintenanceconfig.html#cfn-sagemaker-partnerapp-partnerappmaintenanceconfig-maintenancewindowstart
	//
	MaintenanceWindowStart *string `field:"optional" json:"maintenanceWindowStart" yaml:"maintenanceWindowStart"`
}

